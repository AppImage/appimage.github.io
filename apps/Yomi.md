---
layout: app

permalink: /Yomi/
description: "All your manga, manhwa and manhua sites in one clean, ad-free reader."

icons:
  - Yomi/icons/128x128/yomi.png

screenshots:
  - Yomi/screenshot.png

authors:
  - name: "hmodymac8-droid"
    url: "https://github.com/hmodymac8-droid"

links:
  - type: GitHub
    url: hmodymac8-droid/yomi-manga-manhwa-reader
  - type: Download
    url: https://github.com/hmodymac8-droid/yomi-manga-manhwa-reader/releases

desktop:
  Desktop Entry:
    Name: Yomi
    Exec: AppRun --no-sandbox %U
    Terminal: false
    Type: Application
    Icon: yomi
    StartupWMClass: yomi
    X-AppImage-Version: 1.9.0
    GenericName: Manga Reader
    Keywords: manga
    Comment: All your manga, manhwa and manhua sites in one clean, ad-free reader.
    Categories: Graphics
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
    X-AppImage-Glibc-Required: GLIBC_2.28

electron: {"name":"manga-reader","version":"1.9.0","license":"SEE LICENSE IN LICENSE","description":"Yomi: read manga, manhwa and manhua from all your sites in one place","main":"./out/main/index.js","desktopName":"yomi.desktop","author":"Yomi","dependencies":{"@electron-toolkit/preload":"^3.0.2","@electron-toolkit/utils":"^4.0.0","@fontsource-variable/dm-sans":"^5.3.0","@fontsource-variable/newsreader":"^5.3.0","@fontsource-variable/noto-naskh-arabic":"^5.3.0","@fontsource-variable/noto-sans-arabic":"^5.3.0","@img/sharp-wasm32":"0.35.5","cheerio":"^1.2.0","electron-updater":"^6.8.11","onnxruntime-node":"1.31.1","sharp":"0.35.5"}}
---
