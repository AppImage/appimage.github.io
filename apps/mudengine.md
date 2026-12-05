---
layout: app

permalink: /mudengine/
description: "Modern cross-platform client, terminal and reactive automation engine for MajorMUD / GreaterMUD / Paradigm"

icons:
  - mudengine/icons/1024x1024/mudengine.png

screenshots:
  - mudengine/screenshot.png

authors:
  - name: "rayzorben"
    url: "https://github.com/rayzorben"

links:
  - type: GitHub
    url: rayzorben/mudengine
  - type: Download
    url: https://github.com/rayzorben/mudengine/releases

desktop:
  Desktop Entry:
    Name: mudengine
    Exec: AppRun --no-sandbox %U
    Terminal: false
    Type: Application
    Icon: mudengine
    StartupWMClass: mudengine
    X-AppImage-Version: 0.14.1
    Comment: Modern cross-platform client, terminal and reactive automation engine for
      MajorMUD / GreaterMUD / Paradigm
    Categories: Game
  AppImageHub:
    X-AppImage-Signature: 'directory ''/home/runner/.gnupg'' created keybox ''/home/runner/.gnupg/pubring.kbx''
      created [don''t know]: invalid packet (ctb=0a) no signature found the signature
      could not be verified. Please remember that the signature file (.sig or .asc)
      should be the first file given on the command line.'
    X-AppImage-Type: 2
    X-AppImage-Architecture: x86_64
    X-AppImage-Libc: host
    X-AppImage-Runtime: dynamic
    X-AppImage-Self-Contained: false
    X-AppImage-Glibc-Required: GLIBC_2.25

electron: {"name":"mudengine","version":"0.14.1","description":"Modern cross-platform client, terminal and reactive automation engine for MajorMUD / GreaterMUD / Paradigm","author":"Raymond Bennett <raymond.bennett@gmail.com>","license":"MIT","homepage":"https://github.com/rayzorben/mudengine","repository":{"type":"git","url":"git+https://github.com/rayzorben/mudengine.git"},"bugs":{"url":"https://github.com/rayzorben/mudengine/issues"},"type":"module","main":"./out/main/boot.js","engines":{"node":">=20"},"dependencies":{"@xterm/addon-fit":"0.12.0-beta.333","@xterm/addon-search":"0.17.0-beta.331","@xterm/addon-unicode11":"0.10.0-beta.331","@xterm/addon-web-links":"0.13.0-beta.331","@xterm/addon-webgl":"0.20.0-beta.330","@xterm/xterm":"6.1.0-beta.337","iconv-lite":"^0.6.3","mdb-reader":"^3.2.0","yaml":"^2.9.0"},"allowScripts":{"electron@33.4.11":true,"esbuild@0.21.5":true}}
---
