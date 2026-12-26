---
layout: app

permalink: /Fugue/
description: "Node-based workflows for local AI"
license: "MIT"

icons:
  - Fugue/icons/scalable/fugue.svg
screenshots:
- https://raw.githubusercontent.com/bmaltais/fugue/main/docs/images/hero.png

authors:
  - name: "bmaltais"
    url: "https://github.com/bmaltais"

links:
  - type: GitHub
    url: bmaltais/fugue
  - type: Download
    url: https://github.com/bmaltais/fugue/releases

desktop:
  Desktop Entry:
    Type: Application
    Name: Fugue
    Comment: Node-based workflows for local AI
    Exec: fugue %f
    Icon: fugue
    Terminal: false
    Categories: Utility
    MimeType: application/x-fugue-workflow
    StartupWMClass: fugue
  AppImageHub:
    X-AppImage-UpdateInformation: zsync|https://raw.githubusercontent.com/bmaltais/fugue/appimage-zsync/Fugue-x86_64.AppImage.zsync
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

appdata:
  Type: desktop-application
  ID: io.github.bmaltais.fugue
  Name:
    C: Fugue
  Summary:
    C: Node-based workflows for local AI
  Description:
    C: >-
      <p>Fugue is a node-based app for AI workflows on Linux. You wire steps together (a prompt, a picture, an edit, a clip,
      a song) into a graph and run it.</p>
  
      <p>It runs on your own computer by default, and nothing leaves it unless you say yes, once per service. When a model needs
      more than your GPU, the same workflow can run some or all of its nodes on another machine of yours or on a GPU you rent.</p>
  DeveloperName:
    C: Bernard Maltais
  ProjectLicense: MIT
  Url:
    homepage: https://github.com/bmaltais/fugue
    bugtracker: https://github.com/bmaltais/fugue/issues
  Launchable:
    desktop-id:
    - fugue.desktop
  Screenshots:
  - default: true
    caption:
      C: A text-to-image workflow on the canvas
    thumbnails: []
    source-image:
      url: https://raw.githubusercontent.com/bmaltais/fugue/main/docs/images/hero.png
      lang: C
  ContentRating:
    oars-1.1: {}
---
