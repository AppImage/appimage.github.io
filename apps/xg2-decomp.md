---
layout: app

permalink: /xg2-decomp/
description: "Decompilation and native port of Extreme-G 2 (N64); needs your own ROM"

icons:
  - xg2-decomp/icons/1024x1024/xg2.png

screenshots:
  - xg2-decomp/screenshot.png

authors:
  - name: "jrnelluc"
    url: "https://github.com/jrnelluc"

links:
  - type: GitHub
    url: jrnelluc/xg2-decomp
  - type: Download
    url: https://github.com/jrnelluc/xg2-decomp/releases

desktop:
  Desktop Entry:
    Type: Application
    Name: SkylineDrop
    Comment: Decompilation and native port of Extreme-G 2 (N64)
    Exec: xg2
    Icon: xg2
    Categories: Game
    Terminal: false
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
---
