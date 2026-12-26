---
layout: app

permalink: /PodLocal/
description: "Open-source local-first AI podcast client and knowledge base"
license: "MIT"

icons:
  - PodLocal/icons/256x256/podlocal.png
screenshots:
- https://raw.githubusercontent.com/JinghaoZhao/podlocal/main/assets/webui-reader.png

authors:
  - name: "JinghaoZhao"
    url: "https://github.com/JinghaoZhao"

links:
  - type: GitHub
    url: JinghaoZhao/podlocal
  - type: Download
    url: https://github.com/JinghaoZhao/podlocal/releases

desktop:
  Desktop Entry:
    Name: PodLocal
    Comment: Open-source local-first AI podcast client and knowledge base
    Exec: PodLocal
    Icon: podlocal
    Terminal: false
    Type: Application
    Categories: AudioVideo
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
  ID: app.madvincent.podlocal
  Name:
    C: PodLocal
  Summary:
    C: Open-source local-first AI podcast client and knowledge base
  Description:
    C: >-
      <p>PodLocal is a free, private, open-source AI podcast player, transcriber, and knowledge base. Turn long episodes into
      structured summaries, bilingual transcripts, clickable timestamped Q&amp;A, and exports for Obsidian, Notion, Readwise,
      Anki, Logseq, and Tana.</p>
  ProjectLicense: MIT
  Url:
    homepage: https://podlocal.madvincent.app
    bugtracker: https://github.com/JinghaoZhao/podlocal/issues
  Launchable:
    desktop-id:
    - podlocal.desktop
  Screenshots:
  - default: true
    thumbnails: []
    source-image:
      url: https://raw.githubusercontent.com/JinghaoZhao/podlocal/main/assets/webui-reader.png
      lang: C
  Releases:
  - version: 0.6.1
    unix-timestamp: 1797120000
---
