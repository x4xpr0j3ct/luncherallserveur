# Luncher Serveur - installation en une commande (Windows Server 2022 / 2025)
# Copyright 2026 by thekewaze
#   irm https://git.lesloupssauvages.com/luncherallserveur/raw/main/installer.ps1 | iex
#   & ([scriptblock]::Create((irm https://git.lesloupssauvages.com/luncherallserveur/raw/main/installer.ps1))) 3
& {
    $ErrorActionPreference = 'Stop'
    $ProgressPreference = 'SilentlyContinue'
    [Net.ServicePointManager]::SecurityProtocol = [Net.ServicePointManager]::SecurityProtocol -bor [Net.SecurityProtocolType]::Tls12

    if (-not [Environment]::Is64BitOperatingSystem -or $env:PROCESSOR_ARCHITECTURE -eq 'ARM64') {
        Write-Host '  [E02] Un processeur 64 bits Intel/AMD est necessaire.' -ForegroundColor Red
        return
    }
    $branch = if ($env:LUNCHER_BRANCHE) { $env:LUNCHER_BRANCHE } else { 'main' }
    $url = "https://git.lesloupssauvages.com/luncherallserveur/raw/$branch/dist"
    $headers = @{}
    # LUNCHER_TOKEN : jeton GitHub, pour un depot prive. Il n'est envoye qu'a GitHub.
    # LUNCHER_SOURCE=github : tout vient de GitHub, sans passer par le site.
    if ($env:LUNCHER_TOKEN -or $env:LUNCHER_SOURCE -eq 'github') {
        $url = "https://raw.githubusercontent.com/x4xpr0j3ct/luncherallserveur/$branch/dist"
    }
    if ($env:LUNCHER_TOKEN) { $headers['Authorization'] = "Bearer $env:LUNCHER_TOKEN" }

    $dir = Join-Path $env:TEMP ('luncher-' + [guid]::NewGuid().ToString('N'))
    New-Item -ItemType Directory -Path $dir | Out-Null
    $exe = Join-Path $dir 'LuncherServeur.exe'
    $sums = Join-Path $dir 'SHA256SUMS'
    Write-Host '  Luncher Serveur - Copyright 2026 by thekewaze' -ForegroundColor Cyan
    Write-Host '  Telechargement...'
    try {
        Invoke-WebRequest -UseBasicParsing -Headers $headers -Uri "$url/LuncherServeur.exe" -OutFile $exe
        Invoke-WebRequest -UseBasicParsing -Headers $headers -Uri "$url/SHA256SUMS" -OutFile $sums
    } catch {
        if ($_.Exception.Response) {
            Write-Host '  [E06] Programme introuvable. Verifiez la commande, puis reessayez dans quelques minutes.' -ForegroundColor Red
        } elseif ($_.Exception -is [IO.IOException]) {
            Write-Host '  [E10] Ecriture impossible : disque plein ?' -ForegroundColor Red
        } else {
            Write-Host '  [E31] Telechargement impossible. Verifiez la connexion Internet, puis relancez.' -ForegroundColor Red
        }
        return
    }
    $line = Get-Content $sums | Where-Object { $_ -match 'LuncherServeur\.exe$' } | Select-Object -First 1
    if (-not $line -or (Get-FileHash $exe -Algorithm SHA256).Hash -ne ($line -split '\s+')[0]) {
        Write-Host '  [E07] Fichier corrompu, relancez la commande.' -ForegroundColor Red
        return
    }
    $a = @($args)
    if ($a.Count -gt 0 -and "$($a[0])" -match '^([1-9]|1[0-9]|2[0-9]|3[0-5]|gmod|cs2|l4d2|factorio|reforger|dayz|scum|zomboid|vrising|soulmask|satisfactory|dst|arkse|abiotic|corekeeper|unturned|terraria|vintage|ark|minecraft|palworld|rust|valheim|enshrouded|hytale|fs25|conan|sonsforest|forest|icarus|7days|fivem|ets2|nightingale|windrose)$') { $a = @('installer') + $a }
    & $exe @a
} @args
