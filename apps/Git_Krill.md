---
layout: app

permalink: /Git_Krill/
description: "Lean git client"
license: "MIT"

icons:
  - Git_Krill/icons/128x128/git-krill.png
screenshots:
- https://raw.githubusercontent.com/jean-roland/git-krill/main/docs/screenshots/graph.png

authors:
  - name: "jean-roland"
    url: "https://github.com/jean-roland"

links:
  - type: GitHub
    url: jean-roland/git-krill
  - type: Download
    url: https://github.com/jean-roland/git-krill/releases

desktop:
  Desktop Entry:
    Categories: Development
    Comment: Lean git client
    Exec: git-krill
    StartupWMClass: git-krill
    Icon: git-krill
    Name: Git Krill
    Terminal: false
    Type: Application
  AppImageHub:
    X-AppImage-UpdateInformation: gh-releases-zsync|jean-roland|git-krill|latest|git-krill_*_x86_64.AppImage.zsync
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
