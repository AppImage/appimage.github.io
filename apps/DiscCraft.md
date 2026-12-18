---
layout: app

permalink: /DiscCraft/
description: "Author DVDs and Blu-ray discs with menus, chapters and subtitles"
license: "MIT OR Apache-2.0"

icons:
  - DiscCraft/icons/128x128/io.github.mOqOm.DiscCraft.png

screenshots:
  - DiscCraft/screenshot.png

authors:
  - name: "mOqOm"
    url: "https://github.com/mOqOm"

links:
  - type: GitHub
    url: mOqOm/DiscCraft
  - type: Download
    url: https://github.com/mOqOm/DiscCraft/releases

desktop:
  Desktop Entry:
    Type: Application
    Name: DiscCraft
    GenericName: Disc Authoring
    GenericName[ja]: ディスクオーサリング
    Comment: Author DVDs and Blu-ray discs with menus, chapters and subtitles
    Comment[ja]: メニュー、チャプター、字幕のある DVD と Blu-ray を作る
    Exec: disccraft %f
    Icon: io.github.mOqOm.DiscCraft
    Terminal: false
    Categories: AudioVideo
    MimeType: application/x-disccraft-project
    Keywords: DVD
    StartupWMClass: io.github.mOqOm.DiscCraft
    X-AppImage-Version: 0.1.0-alpha.29
  AppImageHub:
    X-AppImage-UpdateInformation: gh-releases-zsync|mOqOm|DiscCraft|latest|disccraft-*-x86_64.AppImage.zsync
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
    X-AppImage-Payload-License: Apache-2.0
---
