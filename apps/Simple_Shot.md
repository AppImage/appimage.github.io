---
layout: app

permalink: /Simple_Shot/
description: "Simple Shot — screen capture, upload, and product photos for PrestaShop, OpenCart, and WooCommerce"
license: "MIT"

icons:
  - Simple_Shot/icons/128x128/simple-shot.png
screenshots:
- https://raw.githubusercontent.com/prybytkow/simple-shot/main/screenshots/annotate.png

authors:
  - name: "prybytkow"
    url: "https://github.com/prybytkow"

links:
  - type: GitHub
    url: prybytkow/simple-shot
  - type: Download
    url: https://github.com/prybytkow/simple-shot/releases

desktop:
  Desktop Entry:
    Name: Simple Shot
    Exec: AppRun --no-sandbox %U
    Terminal: false
    Type: Application
    Icon: simple-shot
    StartupWMClass: simple-shot
    X-AppImage-Version: 1.0.11
    Comment: Simple Shot — screen capture, upload, and product photos for PrestaShop,
      OpenCart, and WooCommerce
    Categories: Graphics
  AppImageHub:
    X-AppImage-UpdateInformation: gh-releases-zsync|prybytkow|simple-shot|latest|Simple-Shot-*.AppImage.zsync
    X-AppImage-Signature: 'directory ''/home/runner/.gnupg'' created keybox ''/home/runner/.gnupg/pubring.kbx''
      created [don''t know]: invalid packet (ctb=0a) no signature found the signature
      could not be verified. Please remember that the signature file (.sig or .asc)
      should be the first file given on the command line.'
    X-AppImage-Type: 2
    X-AppImage-Architecture: x86_64
    X-AppImage-Libc: host
    X-AppImage-Runtime: static
    X-AppImage-Self-Contained: false
    X-AppImage-Glibc-Required: GLIBC_2.34
    X-AppImage-Payload-License: MIT

electron: {"name":"simple-shot","version":"1.0.11","main":"dist/main/main.js","desktopName":"simple-shot","dependencies":{"@aws-sdk/client-s3":"^3.1143.0","@aws-sdk/s3-request-presigner":"^3.1143.0","basic-ftp":"^6.2.1","electron-updater":"^6.8.11","koffi":"^3.3.2","sharp":"^0.35.5","ssh2-sftp-client":"^12.1.1"},"author":{"name":"Aliaksei Prybytkou","email":"prybytkow@gmail.com","url":"https://prybytkow.ru"},"license":"MIT","description":"Simple Shot — screen capture, upload, and product photos for PrestaShop, OpenCart, and WooCommerce"}
---
