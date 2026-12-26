---
layout: app

permalink: /Lugforth/
description: "Forth interpreter"
license: "Apache-2.0"

icons:
  - Lugforth/icons/256x256/lugforth.png

screenshots:
  - Lugforth/screenshot.png

authors:
  - name: "luginf"
    url: "https://github.com/luginf"

links:
  - type: GitHub
    url: luginf/lugforth
  - type: Download
    url: https://github.com/luginf/lugforth/releases

desktop:
  Desktop Entry:
    Type: Application
    Name: lugforth
    Comment: Forth interpreter
    Exec: lugforth
    Icon: lugforth
    Categories: Development
    Terminal: false
    X-AppImage-Name: lugforth
    X-AppImage-Version: v2026.12.01.3
  AppImageHub:
    X-AppImage-UpdateInformation: gh-releases-zsync|luginf|lugforth|latest|lugforth-*x86_64.AppImage.zsync
    X-AppImage-Signature: 'directory ''/home/runner/.gnupg'' created keybox ''/home/runner/.gnupg/pubring.kbx''
      created [don''t know]: invalid packet (ctb=0a) no signature found the signature
      could not be verified. Please remember that the signature file (.sig or .asc)
      should be the first file given on the command line.'
    X-AppImage-Type: 2
    X-AppImage-Architecture: x86_64
    X-AppImage-Libc: host
    X-AppImage-Runtime: static
    X-AppImage-Self-Contained: false
    X-AppImage-Glibc-Required: GLIBC_2.27
    X-AppImage-Payload-License: Apache-2.0
---
