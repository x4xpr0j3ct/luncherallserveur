package main

import (
	"bytes"
	"encoding/binary"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/url"
	"strconv"
	"time"

	"golang.org/x/net/websocket"
)

func jsonUnmarshal(b []byte, v any) error { return json.Unmarshal(b, v) }

// adminCommand exécute une commande d'administration locale (RCON).
func adminCommand(g *Game, c *GameConfig, line string) (string, error) {
	addr := net.JoinHostPort("127.0.0.1", itoa(c.Ports["rcon"]))
	switch g.ID {
	case "7days":
		return telnet(net.JoinHostPort("127.0.0.1", itoa(c.Ports["telnet"])), line)
	case "ark", "conan":
		return rcon(addr, c.AdminPassword, line)
	case "rust":
		return webRcon(addr, c.AdminPassword, line)
	}
	return "", errors.New("pas de RCON pour ce jeu")
}

// rcon : protocole « Source RCON », une commande par connexion.
func rcon(addr, pass, cmd string) (string, error) {
	conn, err := net.DialTimeout("tcp", addr, 5*time.Second)
	if err != nil {
		return "", err
	}
	defer conn.Close()
	_ = conn.SetDeadline(time.Now().Add(20 * time.Second))
	send := func(id, typ int32, body string) error {
		var b bytes.Buffer
		_ = binary.Write(&b, binary.LittleEndian, []int32{int32(len(body) + 10), id, typ})
		b.WriteString(body + "\x00\x00")
		_, err := conn.Write(b.Bytes())
		return err
	}
	recv := func() (id, typ int32, body string, err error) {
		var h [3]int32
		if err = binary.Read(conn, binary.LittleEndian, &h); err != nil {
			return
		}
		if h[0] < 10 || h[0] > 1<<20 {
			return 0, 0, "", errors.New("réponse RCON invalide")
		}
		b := make([]byte, h[0]-8)
		_, err = io.ReadFull(conn, b)
		return h[1], h[2], string(bytes.TrimRight(b, "\x00")), err
	}
	if err := send(1, 3, pass); err != nil {
		return "", err
	}
	for {
		id, typ, _, err := recv()
		if err != nil {
			return "", err
		}
		if typ == 2 {
			if id == -1 {
				return "", errors.New("mot de passe RCON refusé")
			}
			break
		}
	}
	if err := send(2, 2, cmd); err != nil {
		return "", err
	}
	_, _, body, err := recv()
	if err != nil && cmd == "DoExit" { // le serveur peut couper avant de répondre
		return "", nil
	}
	return body, err
}

// webRcon : protocole WebSocket de Rust.
func webRcon(addr, pass, cmd string) (string, error) {
	cfg, err := websocket.NewConfig("ws://"+addr+"/"+url.PathEscape(pass), "http://127.0.0.1/")
	if err != nil {
		return "", err
	}
	cfg.Dialer = &net.Dialer{Timeout: 5 * time.Second}
	ws, err := websocket.DialConfig(cfg)
	if err != nil {
		return "", errors.New("WebRCON injoignable") // l'erreur d'origine contient le mot de passe
	}
	defer ws.Close()
	_ = ws.SetDeadline(time.Now().Add(20 * time.Second))
	if err := websocket.JSON.Send(ws, map[string]any{"Identifier": 1001, "Message": cmd, "Name": "luncher"}); err != nil {
		return "", err
	}
	for {
		var r struct {
			Identifier int
			Message    string
		}
		if err := websocket.JSON.Receive(ws, &r); err != nil {
			if cmd == "quit" {
				return "", nil
			}
			return "", err
		}
		if r.Identifier == 1001 {
			return r.Message, nil
		}
	}
}

var localClient = &http.Client{Timeout: 20 * time.Second, Transport: &http.Transport{Proxy: nil}}

// palREST appelle l'API d'administration locale de Palworld.
func palREST(c *GameConfig, action string, body any) error {
	b := []byte("{}")
	if body != nil {
		b, _ = json.Marshal(body)
	}
	req, err := http.NewRequest("POST", fmt.Sprintf("http://127.0.0.1:%d/v1/api/%s", c.Ports["rest"], action), bytes.NewReader(b))
	if err != nil {
		return err
	}
	req.SetBasicAuth("admin", c.AdminPassword)
	req.Header.Set("Content-Type", "application/json")
	r, err := localClient.Do(req)
	if err != nil {
		return err
	}
	defer r.Body.Close()
	if r.StatusCode/100 != 2 {
		return fmt.Errorf("API Palworld (%s) : %s", action, r.Status)
	}
	return nil
}

const (
	green  = 0x2ECC71
	red    = 0xE74C3C
	orange = 0xF39C12
	blue   = 0x3498DB
)

// discordSend publie un message ; sans webhook configuré, ne fait rien.
func discordSend(hook string, color int, title, text string) error {
	if hook == "" {
		return nil
	}
	if err := checkWebhook(hook); err != nil {
		return err
	}
	body, _ := json.Marshal(map[string]any{
		"username": "Luncher Serveur", "allowed_mentions": map[string]any{"parse": []string{}},
		"embeds": []any{map[string]any{"title": title, "description": text, "color": color,
			"timestamp": time.Now().UTC().Format(time.RFC3339), "footer": map[string]string{"text": hostName()}}}})
	client := &http.Client{Timeout: 8 * time.Second, Transport: httpClient.Transport}
	var last error
	for try := range 3 {
		r, err := client.Post(hook, "application/json", bytes.NewReader(body))
		if err != nil {
			var ue *url.Error
			if errors.As(err, &ue) {
				err = ue.Err // ne pas écrire le lien secret dans le journal
			}
			last = err
			time.Sleep(time.Duration(try+1) * time.Second)
			continue
		}
		r.Body.Close()
		if r.StatusCode/100 == 2 {
			return nil
		}
		last = fmt.Errorf("réponse %s", r.Status)
		if r.StatusCode != 429 && r.StatusCode < 500 {
			return last
		}
		wait := time.Second
		if n, err := strconv.ParseFloat(r.Header.Get("Retry-After"), 64); err == nil {
			wait = time.Duration(min(n, 10) * float64(time.Second))
		}
		time.Sleep(wait)
	}
	return last
}
