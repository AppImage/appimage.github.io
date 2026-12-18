---
layout: app

permalink: /Anything/
description: "Find files by name and by content, instantly"
license: "MIT"

icons:
  - Anything/icons/128x128/anything.png
screenshots:
- https://raw.githubusercontent.com/prash-p/anything/main/docs/screenshot-light.png

authors:
  - name: "prash-p"
    url: "https://github.com/prash-p"

links:
  - type: GitHub
    url: prash-p/anything
  - type: Download
    url: https://github.com/prash-p/anything/releases

desktop:
  Desktop Entry:
    Type: Application
    Name: Anything
    GenericName: Desktop Search
    Comment: Find files by name and by content, instantly
    Exec: anything
    Icon: anything
    Terminal: false
    Categories: Utility
    Keywords: search
    StartupWMClass: anything
    StartupNotify: true
    X-AppImage-Version: 0.5.1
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
    X-AppImage-Payload-License: MIT

appdata:
  Type: desktop-application
  ID: io.github.prash_p.anything
  Name:
    C: Anything
  Summary:
    C: Find files by name and by content, instantly
  Description:
    C: >-
      <p>Anything lists your files as fast as you can type, and it looks inside
            them as well: PDF, Word, Excel, PowerPoint, OpenDocument, RTF, e-books,
            web pages, plain text and source code. Scanned documents and pictures
            are read with text recognition when Tesseract is installed.</p>
      <ul>
        <li>One box searches file names, folder paths and the text in documents</li>
        <li>Results on every keystroke, also over tens of thousands of files</li>
        <li>A preview shows the page with every match marked</li>
        <li>Phrases, wildcards, regular expressions, and filters for type, size and date</li>
        <li>The index follows changes on disk while the program runs</li>
        <li>Everything stays on your computer</li>
      </ul>
  ProjectLicense: MIT
  Categories:
  - Utility
  - FileTools
  - System
  Keywords:
    C:
    - search
    - find
    - files
    - documents
  Url:
    homepage: https://github.com/prash-p/anything
    bugtracker: https://github.com/prash-p/anything/issues
  Icon:
    stock: anything
  Launchable:
    desktop-id:
    - anything.desktop
  Provides:
    binaries:
    - anything
    - anything-cli
  Screenshots:
  - default: true
    caption:
      C: Searching a folder of documents
    thumbnails: []
    source-image:
      url: https://raw.githubusercontent.com/prash-p/anything/main/docs/screenshot-light.png
      lang: C
  - caption:
      C: The dark theme
    thumbnails: []
    source-image:
      url: https://raw.githubusercontent.com/prash-p/anything/main/docs/screenshot-dark.png
      lang: C
  Releases:
  - version: 0.5.1
    unix-timestamp: 1796947200
  ContentRating:
    oars-1.1: {}
---
