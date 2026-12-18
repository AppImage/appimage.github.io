---
layout: app

permalink: /AccioLauncher/
description: "All eight Harry Potter PC games, downloaded, installed and launched in one click"
license: "GPL-3.0"

icons:
  - AccioLauncher/icons/128x128/be.acciolauncher.AccioLauncher.png

screenshots:
  - AccioLauncher/screenshot.png

authors:
  - name: "ludvdber"
    url: "https://github.com/ludvdber"

links:
  - type: GitHub
    url: ludvdber/AccioLauncher
  - type: Download
    url: https://github.com/ludvdber/AccioLauncher/releases

desktop:
  Desktop Entry:
    Type: Application
    Name: Accio Launcher
    GenericName: Game launcher
    GenericName[fr]: Lanceur de jeux
    GenericName[es]: Lanzador de juegos
    Comment: All eight Harry Potter PC games, downloaded, installed and launched in
      one click
    Comment[fr]: Les huit jeux Harry Potter PC, téléchargés, installés et lancés en
      un clic
    Comment[es]: Los ocho juegos de Harry Potter para PC, descargados, instalados y
      lanzados con un clic
    Exec: AccioLauncher
    Icon: be.acciolauncher.AccioLauncher
    Terminal: false
    Categories: Game
    Keywords: Harry Potter
    StartupWMClass: be.acciolauncher.AccioLauncher
    SingleMainWindow: true
  AppImageHub:
    X-AppImage-Signature: 'directory ''/home/runner/.gnupg'' created keybox ''/home/runner/.gnupg/pubring.kbx''
      created [don''t know]: invalid packet (ctb=0a) no signature found the signature
      could not be verified. Please remember that the signature file (.sig or .asc)
      should be the first file given on the command line.'
    X-AppImage-Type: 2
    X-AppImage-Architecture: x86_64
    X-AppImage-Libc: host
    X-AppImage-Runtime: static
    X-AppImage-Self-Contained: false
    X-AppImage-Glibc-Required: GLIBC_2.35
    X-AppImage-Payload-License: GPL-3.0
---
