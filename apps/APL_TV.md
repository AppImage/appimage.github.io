---
layout: app

permalink: /APL_TV/
description: "Your playlists, live TV, guide, movies and series"

icons:
  - APL_TV/icons/512x512/apl-tv.png

screenshots:
  - APL_TV/screenshot.png

authors:
  - name: "Knikt"
    url: "https://github.com/Knikt"

links:
  - type: GitHub
    url: Knikt/APL-TV
  - type: Download
    url: https://github.com/Knikt/APL-TV/releases

desktop:
  Desktop Entry:
    Type: Application
    Name: APL TV
    GenericName: TV, Movies and Series
    GenericName[fr]: TV, films et séries
    Comment: Your playlists, live TV, guide, movies and series
    Comment[fr]: Tes playlists, la TV en direct, le guide, les films et les séries
    Exec: apl-tv %U
    Icon: apl-tv
    Terminal: false
    Categories: AudioVideo
    Keywords: IPTV
    StartupWMClass: APL TV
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
    X-AppImage-Glibc-Required: GLIBC_2.25

electron: {"name":"apl-tv","productName":"APL TV","version":"3.5.0","description":"APL TV for Linux, Windows and macOS: live TV, guide, movies and series, made for a big screen and a remote, a gamepad or a keyboard.","author":"Knikt (Gero Corp.)","license":"SEE LICENSE IN LICENSE","private":true,"main":"main.js","scripts":{"build":"node build.js","start":"node build.js && electron .","pack:linux":"node build.js --release && node pack.js linux","pack:win":"node build.js --release && node pack.js win32","pack:mac":"node build.js --release && node pack.js darwin"},"devDependencies":{"@electron/packager":"^18.3.6","electron":"^33.4.11","hls.js":"^1.5.20","mpegts.js":"^1.8.0"}}
---
