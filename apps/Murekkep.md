---
layout: app

permalink: /Murekkep/
description: "E-ink style e-book reader for EPUB, PDF, TXT, Markdown, MOBI/AZW3, FB2, DOCX, ODT, RTF, HTML and CBZ comics"

icons:
  - Murekkep/icons/128x128/murekkep.png

screenshots:
  - Murekkep/screenshot.png

authors:
  - name: "Bihruze"
    url: "https://github.com/Bihruze"

links:
  - type: GitHub
    url: Bihruze/murekkep
  - type: Download
    url: https://github.com/Bihruze/murekkep/releases

desktop:
  Desktop Entry:
    Name: Mürekkep
    Exec: AppRun --no-sandbox %U
    Terminal: false
    Type: Application
    Icon: murekkep
    StartupWMClass: murekkep
    X-AppImage-Version: 1.0.6
    GenericName: E-book Reader
    GenericName[tr]: Kitap Okuyucu
    Comment[tr]: E-ink görünümlü kitap okuyucu (EPUB, PDF, MOBI, FB2, DOCX, çizgi roman…)
    Keywords: ebook
    Comment: E-ink style e-book reader for EPUB, PDF, TXT, Markdown, MOBI/AZW3, FB2,
      DOCX, ODT, RTF, HTML and CBZ comics
    MimeType: application/epub+zip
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
    X-AppImage-Glibc-Required: GLIBC_2.25

electron: {"name":"murekkep","productName":"Mürekkep","version":"1.0.6","description":"E-ink görünümlü kitap okuyucu (EPUB, PDF, TXT, MD, MOBI/AZW3, FB2, DOCX, ODT, RTF, HTML, CBZ) — Windows sürümü","license":"MIT","desktopName":"murekkep.desktop","main":"main.js","private":true,"dependencies":{"fast-xml-parser":"^5.12.1","pdfjs-dist":"^6.5.438","yauzl":"^3.4.0"},"homepage":"https://github.com/Bihruze/murekkep"}
---
