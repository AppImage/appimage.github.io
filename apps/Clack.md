---
layout: app

permalink: /Clack/
description: "Native Slack client"
license: "MIT"

icons:
  - Clack/icons/scalable/clack.svg

screenshots:
  - Clack/screenshot.png

authors:
  - name: "some-du6e"
    url: "https://github.com/some-du6e"

links:
  - type: GitHub
    url: some-du6e/clack
  - type: Download
    url: https://github.com/some-du6e/clack/releases

desktop:
  Desktop Entry:
    Type: Application
    Name: Clack
    GenericName: Chat client
    Comment: Native Slack client
    Exec: clack %u
    Icon: clack
    Terminal: false
    Categories: Network
    MimeType: x-scheme-handler/slack
    StartupWMClass: clack
    StartupNotify: true
    Keywords: Slack
    X-AppImage-Version: 0.1.0-alpha.204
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
    X-AppImage-Payload-License: MIT
---
