---
layout: app

permalink: /Muninn/
description: "Local-first Markdown vault with a wikilink graph"
license: "MIT"

icons:
  - Muninn/icons/512x512/muninn.png

screenshots:
  - Muninn/screenshot.png

authors:
  - name: "raythurman2386"
    url: "https://github.com/raythurman2386"

links:
  - type: GitHub
    url: raythurman2386/muninn
  - type: Download
    url: https://github.com/raythurman2386/muninn/releases

desktop:
  Desktop Entry:
    Type: Application
    Name: Muninn
    GenericName: Markdown vault
    Comment: Local-first Markdown vault with a wikilink graph
    Exec: muninn
    Icon: muninn
    Terminal: false
    Categories: Office
    Keywords: markdown
    StartupWMClass: muninn
    Actions: Write
  Desktop Action Write:
    Name: Write
    Exec: muninn
  Desktop Action Graph:
    Name: Graph
    Exec: muninn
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
---
