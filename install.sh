#!/usr/bin/env bash
# Luncher Serveur - installation en une commande (Debian / Ubuntu)
#   curl -fsSL https://raw.githubusercontent.com/x4xpr0j3ct/luncherallserveur/main/install.sh | sudo bash
#   ... | sudo bash -s -- 3        installe directement le jeu n°3 (Palworld)
set -euo pipefail

main() {
	local url="https://raw.githubusercontent.com/x4xpr0j3ct/luncherallserveur/${LUNCHER_BRANCHE:-main}/dist"
	local file=luncher-linux-amd64 dest=/opt/luncher/bin here tmp
	local -a auth=()
	die() { printf '\e[31m  ✖ %s\e[0m\n' "$*" >&2; exit 1; }

	[ "$(uname -s)" = Linux ] || die "Ce script est pour Linux. Sous Windows, lancez installer-windows.bat"
	[ "$(uname -m)" = x86_64 ] || die "Un processeur 64 bits Intel/AMD est nécessaire."
	[ "$(id -u)" = 0 ] || die "Relancez la commande avec sudo."
	command -v apt-get >/dev/null || die "Seuls Debian et Ubuntu sont pris en charge."
	[ -d /run/systemd/system ] || die "systemd est absent : utilisez un vrai VPS, pas un conteneur."
	# Dépôt privé : LUNCHER_TOKEN contient un jeton GitHub en lecture seule.
	[ -z "${LUNCHER_TOKEN:-}" ] || auth=(-H "Authorization: Bearer $LUNCHER_TOKEN")

	mkdir -p "$dest"
	tmp=$(mktemp -d "$dest/.telechargement-XXXXXX")
	# shellcheck disable=SC2064
	trap "rm -rf '$tmp'" EXIT

	here=$(cd "$(dirname "${BASH_SOURCE[0]:-/}")" && pwd)
	if [ -f "${BASH_SOURCE[0]:-}" ] && [ -f "$here/dist/$file" ]; then
		cp "$here/dist/$file" "$here/dist/SHA256SUMS" "$tmp/"
	else
		command -v curl >/dev/null || { apt-get update -qq; apt-get install -y -qq curl ca-certificates >/dev/null; }
		echo "  Téléchargement de Luncher Serveur..."
		for f in "$file" SHA256SUMS; do
			curl -fsSL --retry 3 ${auth[@]+"${auth[@]}"} -o "$tmp/$f" "$url/$f" ||
				die "Téléchargement impossible. Si le dépôt GitHub est privé, voir le README (LUNCHER_TOKEN)."
		done
	fi
	(cd "$tmp" && sha256sum --quiet --ignore-missing -c SHA256SUMS) || die "Fichier corrompu, relancez la commande."
	chmod 755 "$tmp/$file"
	mv -f "$tmp/$file" "$dest/luncher"
	rm -rf "$tmp"
	unset LUNCHER_TOKEN
	"$dest/luncher" preparer

	# Avec « curl | bash », l'entrée standard est le script : on rebranche le clavier.
	if (: </dev/tty) 2>/dev/null; then exec </dev/tty; else exec </dev/null; fi
	case "${1:-}" in
		"") exec "$dest/luncher" ;;
		[1-9] | 1[0-7] | ark | minecraft | palworld | rust | valheim | enshrouded | hytale | fs25 | conan | sonsforest | forest | icarus | 7days | fivem | ets2 | nightingale | windrose) exec "$dest/luncher" installer "$@" ;;
		*) exec "$dest/luncher" "$@" ;;
	esac
}

main "$@"
