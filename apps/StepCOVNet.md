---
layout: app

permalink: /StepCOVNet/
description: "Generate playable StepMania charts from audio with AI"
license: "Apache-2.0"

icons:
  - StepCOVNet/icons/512x512/stepcovnet.png

screenshots:
  - StepCOVNet/screenshot.png

authors:
  - name: "cpuguy96"
    url: "https://github.com/cpuguy96"

links:
  - type: GitHub
    url: cpuguy96/StepCOVNet
  - type: Download
    url: https://github.com/cpuguy96/StepCOVNet/releases

desktop:
  Desktop Entry:
    Type: Application
    Name: StepCOVNet
    GenericName: StepMania Chart Generator
    Comment: Generate playable StepMania charts from audio with AI
    Exec: AppRun
    Icon: stepcovnet
    Categories: AudioVideo
    Terminal: false
    X-AppImage-Version: 2.1.0
  AppImageHub:
    X-AppImage-UpdateInformation: gh-releases-zsync|cpuguy96|StepCOVNet|latest|StepCOVNet-x86_64.AppImage.zsync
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
    X-AppImage-Payload-License: Apache-2.0

appdata:
  Type: desktop-application
  ID: net.stepcov.desktop
  Name:
    C: StepCOVNet
  Summary:
    C: Generate playable StepMania charts from audio with AI
  Description:
    C: >-
      <p>StepCOVNet Desktop Studio generates playable 5-difficulty StepMania, ITGmania, and Project OutFox charts directly from
      MP3, WAV, OGG, FLAC, or M4A audio files using deep learning.</p>
  
      <p>Runs locally offline with built-in chart preview, quick offset and metadata polish, batch song pack export, and optional
      NVIDIA GPU acceleration.</p>
  DeveloperName:
    C: cpuguy96
  ProjectLicense: Apache-2.0
  Url:
    homepage: https://stepcov.net
    bugtracker: https://github.com/cpuguy96/StepCOVNet/issues
    help: https://github.com/cpuguy96/StepCOVNet
  Launchable:
    desktop-id:
    - stepcovnet.desktop
  Provides:
    binaries:
    - AppRun
  Releases:
  - version: 2.1.0
    unix-timestamp: 1798243200
  ContentRating:
    oars-1.1: {}
---
