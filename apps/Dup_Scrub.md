---
layout: app

permalink: /Dup_Scrub/
description: "Fast 3-stage duplicate file finder"

icons:
  - Dup_Scrub/icons/256x256/sc-dup-scrub.png

screenshots:
  - Dup_Scrub/screenshot.png

authors:
  - name: "sc-software-tools"
    url: "https://github.com/sc-software-tools"

links:
  - type: GitHub
    url: sc-software-tools/sc-utility-suite-dist
  - type: Download
    url: https://github.com/sc-software-tools/sc-utility-suite-dist/releases

desktop:
  Desktop Entry:
    Type: Application
    Name: Dup Scrub
    GenericName: Duplicate File Finder
    Comment: Fast 3-stage duplicate file finder
    Exec: sc-dup-scrub %F
    Icon: sc-dup-scrub
    Terminal: false
    Categories: Utility
    StartupWMClass: DupScrub.Desktop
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
    X-AppImage-Glibc-Required: GLIBC_2.33
---
