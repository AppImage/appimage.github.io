---
layout: app

permalink: /Jiyue/
description: "Local-first Markdown notes app with live preview, CJK search and S3 sync"
license: "Apache-2.0 OR MIT"

icons:
  - Jiyue/icons/128x128/jiyue.png
screenshots:
- https://raw.githubusercontent.com/limitcool/jiyue/main/docs/images/hero-ink.png

authors:
  - name: "limitcool"
    url: "https://github.com/limitcool"

links:
  - type: GitHub
    url: limitcool/jiyue
  - type: Download
    url: https://github.com/limitcool/jiyue/releases

desktop:
  Desktop Entry:
    Categories: Office
    Comment: 'Jiyue: a local-first Markdown note-taking app.'
    Exec: jiyue %F
    Icon: jiyue
    Name: Jiyue
    Terminal: false
    Type: Application
    MimeType: text/markdown
    X-AppImage-Version: 0.5.4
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
    X-AppImage-Payload-License: Apache-2.0

appdata:
  Type: desktop-application
  ID: com.limitcool.jiyue
  Name:
    C: Jiyue
  Summary:
    C: Local-first Markdown notes app with live preview, CJK search and S3 sync
  Description:
    C: >-
      <p>Jiyue is a local-first Markdown note-taking app built with Rust and GPUI. Your notes stay as plain Markdown files in
      normal folders on your disk, with live preview, wikilinks, backlinks, knowledge graph, full-text CJK/English search, local
      version history, and S3/WebDAV sync.</p>
  DeveloperName:
    C: limitcool
  ProjectLicense: Apache-2.0 OR MIT
  Url:
    homepage: https://github.com/limitcool/jiyue
    bugtracker: https://github.com/limitcool/jiyue/issues
  Launchable:
    desktop-id:
    - jiyue.desktop
  Provides:
    binaries:
    - jiyue
  Screenshots:
  - default: true
    caption:
      C: Live preview with tables, callouts, sidebar and outline panel
    thumbnails: []
    source-image:
      url: https://raw.githubusercontent.com/limitcool/jiyue/main/docs/images/hero-ink.png
      lang: C
  ContentRating:
    oars-1.1: {}
---
