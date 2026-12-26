---
layout: app

permalink: /NidoOffice/
description: "NidoOffice: Local-First AI Office Suite (Docs, Sheets, Slides, PDF, Markdown, HTML)"

icons:
  - NidoOffice/icons/128x128/nidooffice.png

screenshots:
  - NidoOffice/screenshot.png

authors:
  - name: "stevedat"
    url: "https://github.com/stevedat"

links:
  - type: GitHub
    url: stevedat/nidooffice-releases
  - type: Download
    url: https://github.com/stevedat/nidooffice-releases/releases

desktop:
  Desktop Entry:
    Name: NidoOffice
    Exec: AppRun --no-sandbox %U
    Terminal: false
    Type: Application
    Icon: nidooffice
    StartupWMClass: nidooffice
    X-AppImage-Version: 0.13.4
    Comment: 'NidoOffice: Local-First AI Office Suite (Docs, Sheets, Slides, PDF, Markdown,
      HTML)'
    MimeType: application/vnd.openxmlformats-officedocument.wordprocessingml.document
    Categories: Office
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
    X-AppImage-Glibc-Required: GLIBC_2.34

electron: {"name":"nidooffice","productName":"NidoOffice","version":"0.13.4","license":"UNLICENSED","homepage":"https://office.nido-holdings.com","private":true,"description":"NidoOffice: Local-First AI Office Suite (Docs, Sheets, Slides, PDF, Markdown, HTML)","main":"out/main/index.js","desktopName":"nidooffice.desktop","author":"NidoOffice"}
---
