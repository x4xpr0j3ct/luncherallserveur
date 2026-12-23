@echo off
rem Luncher Serveur - Windows Server 2022 / 2025 - Copyright 2026 by thekewaze
rem Double-cliquez pour ouvrir le menu, ou :  installer-windows.bat 3
setlocal
title Luncher Serveur
color 0F
set "EXE=%~dp0dist\LuncherServeur.exe"
if not exist "%EXE%" set "EXE=%~dp0LuncherServeur.exe"
if not exist "%EXE%" goto telecharger

set "CMDJEU="
if "%~1"=="" goto lancer
for %%G in (1 2 3 4 5 6 7 8 9 10 11 12 13 14 15 16 17 18 19 20 21 22 23 24 25 26 27 28 29 30 31 32 33 34 35 gmod cs2 l4d2 factorio reforger dayz scum zomboid vrising soulmask satisfactory dst arkse abiotic corekeeper unturned terraria vintage ark minecraft palworld rust valheim enshrouded hytale fs25 conan sonsforest forest icarus 7days fivem ets2 nightingale windrose) do if /i "%~1"=="%%G" set "CMDJEU=installer"
:lancer
"%EXE%" %CMDJEU% %*
goto fin

:telecharger
powershell -NoProfile -ExecutionPolicy Bypass -Command "$h=@{}; $u='https://git.lesloupssauvages.com/luncherallserveur/raw/main/installer.ps1'; if($env:LUNCHER_TOKEN -or $env:LUNCHER_SOURCE -eq 'github'){$u='https://raw.githubusercontent.com/x4xpr0j3ct/luncherallserveur/main/installer.ps1'}; if($env:LUNCHER_TOKEN){$h.Authorization='Bearer '+$env:LUNCHER_TOKEN}; [Net.ServicePointManager]::SecurityProtocol='Tls12'; try { $s=Invoke-RestMethod -Headers $h $u } catch { Write-Host '[E31] Telechargement impossible : placez LuncherServeur.exe a cote de ce fichier.' -ForegroundColor Red; exit 1 }; & ([scriptblock]::Create($s)) %*"

:fin
if errorlevel 1 pause
endlocal
