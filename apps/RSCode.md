---
layout: app

permalink: /RSCode/
description: "Code Editing. Redefined."
license: "Apache-2.0"

icons:
  - RSCode/icons/512x512/rscode.png

screenshots:
  - RSCode/screenshot.png

authors:
  - name: "rokartur"
    url: "https://github.com/rokartur"

links:
  - type: GitHub
    url: rokartur/rscode
  - type: Download
    url: https://github.com/rokartur/rscode/releases

desktop:
  Desktop Entry:
    X-AppImage-Homepage: https://github.com/rokartur/rscode
    X-AppImage-Name: RSCode
    X-AppImage-Version: 1.151.0.3
    X-AppImage-Arch: x86_64
    X-AppImage-UpdateURL: https://github.com/rokartur/rscode
    Name: RSCode
    Comment: Code Editing. Redefined.
    GenericName: Text Editor
    Exec: rscode %F
    Icon: rscode
    Type: Application
    StartupNotify: false
    StartupWMClass: com.rokartur.rscode
    Categories: TextEditor
    MimeType: application/x-rscode-workspace
    Actions: new-empty-window
    Keywords: vscode
  Desktop Action new-empty-window:
    Name: New Empty Window
    Name[cs]: Nové prázdné okno
    Name[de]: Neues leeres Fenster
    Name[es]: Nueva ventana vacía
    Name[fr]: Nouvelle fenêtre vide
    Name[it]: Nuova finestra vuota
    Name[ja]: 新しい空のウィンドウ
    Name[ko]: 새 빈 창
    Name[ru]: Новое пустое окно
    Name[zh_CN]: 新建空窗口
    Name[zh_TW]: 開新空視窗
    Exec: rscode --new-window %F
    Icon: rscode
  AppImageHub:
    X-AppImage-UpdateInformation: gh-releases-zsync|rokartur|rscode|latest|RSCode-*-linux-x64.AppImage.zsync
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
    X-AppImage-Payload-License: Apache-2.0
---
