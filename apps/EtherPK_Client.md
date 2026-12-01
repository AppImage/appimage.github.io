---
layout: app

permalink: /EtherPK_Client/
description: "Notes, journals and tasks, in a folder of your own or encrypted and synced."

icons:
  - EtherPK_Client/icons/512x512/etherpk.png

screenshots:
  - EtherPK_Client/screenshot.png

authors:
  - name: "appsoftwareltd"
    url: "https://github.com/appsoftwareltd"

links:
  - type: GitHub
    url: appsoftwareltd/etherpk-client
  - type: Download
    url: https://github.com/appsoftwareltd/etherpk-client/releases

desktop:
  Desktop Entry:
    Name: EtherPK
    Exec: AppRun %U
    Terminal: false
    Type: Application
    Icon: etherpk
    StartupWMClass: EtherPK
    X-AppImage-Version: 1.1.2
    StartupNotify: true
    Comment: Notes, journals and tasks, in a folder of your own or encrypted and synced.
    MimeType: text/markdown
    Categories: Office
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

electron: {"name":"etherpk","version":"1.1.2","license":"Elastic-2.0","private":true,"description":"Notes, journals and tasks","type":"module","main":"dist/main.cjs","author":{"name":"App Software Ltd","url":"https://www.appsoftware.com"},"desktopName":"etherpk.desktop","homepage":"https://etherpk.com"}
---
