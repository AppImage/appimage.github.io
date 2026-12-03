---
layout: app

permalink: /ExoShelf/
description: "Local-first ebook library and reader"
license: "GPL-3.0-or-later"

icons:
  - ExoShelf/icons/128x128/exoshelf.png
screenshots:
- https://exoshelf.github.io/img/library.png

authors:
  - name: "tuunanet"
    url: "https://github.com/tuunanet"

links:
  - type: GitHub
    url: tuunanet/exoshelf
  - type: Download
    url: https://github.com/tuunanet/exoshelf/releases

desktop:
  Desktop Entry:
    Name: ExoShelf
    Exec: AppRun %U
    Terminal: false
    Type: Application
    Icon: exoshelf
    StartupWMClass: exoshelf
    X-AppImage-Version: 0.2.3
    Categories: Utility
    Keywords: ebook
    Comment: Local-first ebook library and reader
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
    X-AppImage-Glibc-Required: GLIBC_2.34
    X-AppImage-Payload-License: GPL-3.0

appdata:
  Type: desktop-application
  ID: com.exoshelf.app
  Name:
    C: ExoShelf
  Summary:
    C: Local-first ebook library and reader
  Description:
    C: >-
      <p>ExoShelf is a local-first ebook library and reader for Linux. Point it
            at a folder of EPUB and PDF files: ExoShelf indexes the metadata and
            covers into a local SQLite database, keeps your collections and
            reading progress, and opens each book in a reader. It works offline
            and needs no account; optional sync moves that state between machines
            through a folder that a cloud client such as Dropbox, Google Drive,
            Nextcloud, or Syncthing already mirrors, without calling the provider
            API.</p>
      <ul>
        <li>A bookshelf view with covers, format badges, and reading progress</li>
        <li>Collections, watched folders, and multi-select to organize many books at once</li>
        <li>An EPUB reader with custom fonts, themes, and a two-page spread</li>
        <li>A PDF reader with smooth zoom, dark mode, and presentation mode</li>
        <li>Bookmarks, highlights, and notes in both readers</li>
        <li>Search in the library and search inside a book (Ctrl+F)</li>
        <li>A reading position for each book, so that the book opens where you stopped</li>
      </ul>
  DeveloperName:
    C: Tuomo Tuunanen
  ProjectLicense: GPL-3.0-or-later
  Url:
    homepage: https://github.com/tuunanet/exoshelf
    bugtracker: https://github.com/tuunanet/exoshelf/issues
  Launchable:
    desktop-id:
    - com.exoshelf.app.desktop
  Screenshots:
  - default: true
    caption:
      C: The library bookshelf with covers, collections, and reading progress
    thumbnails: []
    source-image:
      url: https://exoshelf.github.io/img/library.png
      lang: C
  - caption:
      C: 'The EPUB reader: a two-page spread with highlighted passages and the appearance panel'
    thumbnails: []
    source-image:
      url: https://exoshelf.github.io/img/epub-reader.png
      lang: C
  - caption:
      C: 'The PDF reader: a page in the dark theme with the appearance panel open'
    thumbnails: []
    source-image:
      url: https://exoshelf.github.io/img/pdf-reader.png
      lang: C
  Releases:
  - version: 0.2.3
    unix-timestamp: 1796256000
  - version: 0.2.0
    unix-timestamp: 1796083200
  - version: 0.1.12
    unix-timestamp: 1795737600
  - version: 0.1.11
    unix-timestamp: 1794873600
  - version: 0.1.10
    unix-timestamp: 1794355200
  - version: 0.1.9
    unix-timestamp: 1793750400
  - version: 0.1.8
    unix-timestamp: 1793750400
  - version: 0.1.7
    unix-timestamp: 1793750400
  - version: 0.1.6
    unix-timestamp: 1793664000
  - version: 0.1.5
    unix-timestamp: 1793577600
  - version: 0.1.4
    unix-timestamp: 1793577600
  - version: 0.1.3
    unix-timestamp: 1793404800
  - version: 0.1.2
    unix-timestamp: 1793145600
  - version: 0.1.1
    unix-timestamp: 1792886400
  - version: 0.1.0
    unix-timestamp: 1792540800
  ContentRating:
    oars-1.1: {}

electron: {"name":"exoshelf","version":"0.2.3","private":true,"description":"Local-first ebook library manager (bookshelf style) built with Electron + React + a Rust sidecar.","homepage":"https://github.com/tuunanet/exoshelf","license":"GPL-3.0-or-later","main":"electron/dist/main.cjs","packageManager":"pnpm@10.34.5","desktopName":"exoshelf.desktop"}
---
