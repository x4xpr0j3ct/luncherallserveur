#!/usr/bin/env bash
# Luncher Serveur - installation en une commande (Debian / Ubuntu)
# © 2026 by thekewaze
#   curl -fsSL https://git.lesloupssauvages.com/luncherallserveur/raw/main/install.sh | sudo bash
#   ... | sudo bash -s -- 3        installe directement le jeu n°3 (Palworld)
set -euo pipefail

main() {
	local url="https://git.lesloupssauvages.com/luncherallserveur/raw/${LUNCHER_BRANCHE:-main}/dist"
	local file=luncher-linux-amd64 dest=/opt/luncher/bin here tmp rc os
	local -a auth=()
	# Codes d'erreur : voir « Codes d'erreur » dans le README. E30 = code de sortie 30.
	die() {
		local code=$1
		shift
		printf '\e[31m  ✖ [%s] %s\e[0m\n' "$code" "$*" >&2
		exit "$((10#${code#E}))"
	}
	trap 'die E99 "Erreur inattendue à la ligne $LINENO de install.sh. Relancez la commande."' ERR

	[ "$(uname -s)" = Linux ] || die E01 "Ce script est pour Linux. Sous Windows, lancez installer-windows.bat"
	[ "$(uname -m)" = x86_64 ] || die E02 "Un processeur 64 bits Intel/AMD est nécessaire."
	[ "$(id -u)" = 0 ] || die E03 "Relancez la commande avec sudo."
	command -v apt-get >/dev/null || die E04 "Seuls Debian et Ubuntu sont pris en charge."
	# shellcheck disable=SC1091
	os=$(. /etc/os-release 2>/dev/null && echo "${ID:-} ${VERSION_ID:-}") || os=
	case $os in
		"ubuntu 22.04" | "ubuntu 24.04" | "ubuntu 26.04" | "ubuntu 26.10" | "debian 12" | "debian 13") echo "  Système : $os" ;;
		*) printf '\e[33m  ! Système non testé : %s. Conseillés : Ubuntu 26.04 LTS ou Debian 13. On essaie quand même.\e[0m\n' "${os:-inconnu}" ;;
	esac
	[ -d /run/systemd/system ] || die E05 "systemd est absent : utilisez un vrai VPS, pas un conteneur."
	# LUNCHER_TOKEN : jeton GitHub, pour un dépôt privé. Il n'est envoyé qu'à GitHub.
	# LUNCHER_SOURCE=github : tout vient de GitHub, sans passer par le site.
	if [ -n "${LUNCHER_TOKEN:-}" ] || [ "${LUNCHER_SOURCE:-}" = github ]; then
		url="https://raw.githubusercontent.com/x4xpr0j3ct/luncherallserveur/${LUNCHER_BRANCHE:-main}/dist"
	fi
	[ -z "${LUNCHER_TOKEN:-}" ] || auth=(-H "Authorization: Bearer $LUNCHER_TOKEN")

	mkdir -p "$dest" || die E20 "Dossier $dest impossible à créer : disque plein ou en lecture seule ?"
	tmp=$(mktemp -d "$dest/.telechargement-XXXXXX") || die E20 "Dossier $dest impossible à écrire : disque plein ou en lecture seule ?"
	# shellcheck disable=SC2064
	trap "rm -rf '$tmp'" EXIT

	here=$(cd "$(dirname "${BASH_SOURCE[0]:-/}")" && pwd)
	if [ -f "${BASH_SOURCE[0]:-}" ] && [ -f "$here/dist/$file" ]; then
		cp "$here/dist/$file" "$here/dist/SHA256SUMS" "$tmp/"
	else
		command -v curl >/dev/null || { apt-get update -qq && apt-get install -y -qq curl ca-certificates >/dev/null; } ||
			die E21 "curl ne s'installe pas. Tapez : sudo dpkg --configure -a && sudo apt-get update, puis relancez."
		echo "  Luncher Serveur  ·  © 2026 by thekewaze"
		echo "  Téléchargement..."
		for f in "$file" SHA256SUMS; do
			rc=0
			curl -fsSL --retry 3 ${auth[@]+"${auth[@]}"} -o "$tmp/$f" "$url/$f" || rc=$?
			case $rc in
				0) ;;
				22) die E06 "Programme introuvable. Vérifiez la commande, puis réessayez dans quelques minutes." ;;
				23) die E10 "Disque plein. Libérez de la place : df -h" ;;
				*) die E31 "Téléchargement impossible (curl $rc). Vérifiez la connexion Internet du VPS, puis relancez." ;;
			esac
		done
	fi
	(cd "$tmp" && sha256sum --quiet --ignore-missing -c SHA256SUMS) || die E07 "Fichier corrompu, relancez la commande."
	chmod 755 "$tmp/$file"
	mv -f "$tmp/$file" "$dest/luncher"
	rm -rf "$tmp"
	unset LUNCHER_TOKEN
	"$dest/luncher" preparer || exit $? # le programme a déjà affiché son code
	trap - ERR

	# Avec « curl | bash », l'entrée standard est le script : on rebranche le clavier.
	if (: </dev/tty) 2>/dev/null; then exec </dev/tty; else exec </dev/null; fi
	case "${1:-}" in
		"") exec "$dest/luncher" ;;
		[1-9] | 1[0-9] | 2[0-9] | 3[0-5] | gmod | cs2 | l4d2 | factorio | reforger | dayz | scum | zomboid | vrising | soulmask | satisfactory | dst | arkse | abiotic | corekeeper | unturned | terraria | vintage | ark | minecraft | palworld | rust | valheim | enshrouded | hytale | fs25 | conan | sonsforest | forest | icarus | 7days | fivem | ets2 | nightingale | windrose) exec "$dest/luncher" installer "$@" ;;
		*) exec "$dest/luncher" "$@" ;;
	esac
}

main "$@"
