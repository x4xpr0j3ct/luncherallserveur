package main

import (
	"bytes"
	"context"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"golang.org/x/net/html"
)

const fsTestKey = "ABCDE-12345-FGHIJ-67890"

func fsRow(id, file string) string {
	return `<tr><td class="download-table-file">` + file + `</td><td><button type="submit" name="downloadId" value="` + id + `">Download</button></td></tr>`
}

func fsCard(title, defaults, rows string) string {
	return `<div class="product-card"><div class="product-card-row"><h3 class="product-card-title">` + title + `</h3>
<form class="download-form download-primary-form" method="post" action="/download.php" data-default-downloads='` + defaults + `'>
<input type="hidden" name="token" value="t1"><input type="hidden" name="downloadId" value="99">
<button type="submit">Download</button><table class="download-table">` + rows + `</table></form></div></div>`
}

func TestFSPortalFile(t *testing.T) {
	dlc := fsCard("Highlands Fishing Expansion", `{"windows":{"id":7}}`, fsRow("7", "FarmingSimulator25_highlandsFishingPack_1_1_0_0_ESD.exe"))
	for _, x := range []struct{ page, want string }{
		{dlc + fsCard("Farming Simulator 25", `{"windows":{"id":1},"macos":{"id":2}}`, fsRow("1", "FarmingSimulator2025_1_9_0_0_ESD.img")+fsRow("2", "FarmingSimulator2025_1_9_0_0.dmg")+fsRow("3", "FarmingSimulator2025_1_9_0_0_ESD.zip")), "3"},
		{fsCard("Farming Simulator 25", `{"windows":{"id":"5","caption":"x"}}`, ""), "5"},
		{dlc, ""},
		{fsCard("Farming Simulator 22", `{"windows":{"id":4}}`, fsRow("4", "FarmingSimulator2022_ESD.zip")), ""},
		{fsCard("Farming Simulator 25", `{"macos":{"id":2}}`, fsRow("2", "FarmingSimulator2025_mac.zip")), ""},
		{"<p>rien</p>", ""},
	} {
		doc, _ := html.Parse(strings.NewReader(x.page))
		f, err := fsPortalFile(doc)
		if x.want == "" {
			if err == nil {
				t.Errorf("accepté à tort : %+v", f)
			}
			continue
		}
		if err != nil || f.fields.Get("downloadId") != x.want || f.fields.Get("token") != "t1" {
			t.Errorf("%+v %v, attendu %s", f, err, x.want)
		}
	}
}

func TestFSPortalDownload(t *testing.T) {
	useTemp(t)
	fsRetry = time.Millisecond
	data := bytes.Repeat([]byte("ferme"), 200000)
	asked, parts := 0, 0
	resume := true
	mux := http.NewServeMux()
	form := `<form action="/downloads.php"><input name="activationKey"></form>`
	mux.HandleFunc("/downloads.php", func(w http.ResponseWriter, r *http.Request) {
		if r.Method == "GET" {
			http.SetCookie(w, &http.Cookie{Name: "PHPSESSID", Value: "s"})
			fmt.Fprint(w, form)
		} else if c, err := r.Cookie("PHPSESSID"); err != nil || c.Value != "s" || r.FormValue("activationKey") != fsTestKey {
			fmt.Fprint(w, `<div class="messagebox">Invalid key</div>`+form)
		} else {
			fmt.Fprint(w, fsCard("Farming Simulator 25", `{}`, fsRow("3", "FarmingSimulator2025_ESD.zip")))
		}
	})
	mux.HandleFunc("/download.php", func(w http.ResponseWriter, r *http.Request) {
		asked++
		if r.Method != "POST" || r.FormValue("downloadId") != "3" || r.FormValue("token") != "t1" {
			t.Error("demande incorrecte", r.Form)
		}
		http.Redirect(w, r, "/cdn/FarmingSimulator2025_ESD.zip?sig=x", http.StatusSeeOther)
	})
	mux.HandleFunc("/cdn/", func(w http.ResponseWriter, r *http.Request) {
		parts++
		from := 0
		if h := r.Header.Get("Range"); h != "" && resume {
			fmt.Sscanf(h, "bytes=%d-", &from)
			w.Header().Set("Content-Range", fmt.Sprintf("bytes %d-%d/%d", from, len(data)-1, len(data)))
		}
		w.Header().Set("Content-Length", itoa(len(data)-from))
		if from > 0 {
			w.WriteHeader(http.StatusPartialContent)
		}
		end := len(data)
		if parts < 3 { // deux coupures
			end = from + 300000
		}
		_, _ = w.Write(data[from:end])
	})
	s := httptest.NewServer(mux)
	defer s.Close()
	dir := fsInstallers()
	get := func(key string) error {
		return fsPortalDownload(context.Background(), s.URL+"/downloads.php", key, dir, io.Discard)
	}
	if err := get("AAAAA-AAAAA-AAAAA-AAAAA"); err == nil || !strings.Contains(err.Error(), "Invalid key") || codeOf(err).Code != "E61" || asked != 0 {
		t.Fatal(err, asked)
	}
	if err := get(fsTestKey); err != nil {
		t.Fatal(err)
	}
	if b, _ := os.ReadFile(filepath.Join(dir, "FarmingSimulator2025_ESD.zip")); !bytes.Equal(b, data) || asked != 1 || parts != 3 {
		t.Fatal("fichier incorrect ou demandé plusieurs fois", len(b), asked, parts)
	}
	if _, archive := fsFindInstaller(dir); archive == "" {
		t.Error("archive non reconnue")
	}
	// Sans reprise possible : erreur nette, et aucun fichier incomplet ne reste.
	os.RemoveAll(dir)
	parts, resume = 0, false
	if err := get(fsTestKey); err == nil {
		t.Error("coupure acceptée")
	}
	if l, _ := os.ReadDir(dir); len(l) != 0 {
		t.Error("reste :", l)
	}
}

func TestFSKey(t *testing.T) {
	useTemp(t)
	for _, k := range []string{"x", "ABCDE", "ABCDE-ABCDE", "ABCDE-ABCDE-ABCDE-ABC;E"} {
		if _, err := cleanFSKey(k); err == nil {
			t.Error(k)
		}
	}
	t.Setenv(fsKeyEnv, "")
	o := installOpts{Key: " abcde-12345-fghij-67890 "}
	if err := fsAskKey(&o); err != nil || takeFSKey() != fsTestKey || os.Getenv(fsKeyEnv) != "" {
		t.Error(err)
	}
}
