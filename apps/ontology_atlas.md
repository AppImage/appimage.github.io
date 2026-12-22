---
layout: app

permalink: /ontology_atlas/
description: "Ontology Atlas: a desktop app for work you hand to AI agents"
license: "MIT"

icons:
  - ontology_atlas/icons/128x128/ontology-atlas.png

screenshots:
  - ontology_atlas/screenshot.png

authors:
  - name: "wlsdks"
    url: "https://github.com/wlsdks"

links:
  - type: GitHub
    url: wlsdks/ontology-atlas
  - type: Download
    url: https://github.com/wlsdks/ontology-atlas/releases

desktop:
  Desktop Entry:
    Categories: Development
    Comment: 'Ontology Atlas: a desktop app for work you hand to AI agents'
    Exec: ontology-atlas
    StartupWMClass: ontology-atlas
    Icon: ontology-atlas
    Name: Ontology Atlas
    Terminal: false
    Type: Application
    MimeType: x-scheme-handler/ontology-atlas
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
