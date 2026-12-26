---
layout: app

permalink: /ResearcherOS/
description: "ResearcherOS desktop application"

icons:
  - ResearcherOS/icons/1024x1024/researchos-desktop.png

screenshots:
  - ResearcherOS/screenshot.png

authors:
  - name: "CognitiveAISystems"
    url: "https://github.com/CognitiveAISystems"

links:
  - type: GitHub
    url: CognitiveAISystems/ResearcherOS
  - type: Download
    url: https://github.com/CognitiveAISystems/ResearcherOS/releases

desktop:
  Desktop Entry:
    Name: ResearcherOS
    Exec: AppRun --no-sandbox %U
    Terminal: false
    Type: Application
    Icon: researchos-desktop
    StartupWMClass: ResearcherOS
    X-AppImage-Version: 0.4.5
    Comment: ResearcherOS desktop application
    Categories: Science
  AppImageHub:
    X-AppImage-Signature: 'directory ''/home/runner/.gnupg'' created keybox ''/home/runner/.gnupg/pubring.kbx''
      created [don''t know]: invalid packet (ctb=0a) no signature found the signature
      could not be verified. Please remember that the signature file (.sig or .asc)
      should be the first file given on the command line.'
    X-AppImage-Type: 2
    X-AppImage-Architecture: x86_64
    X-AppImage-Libc: host
    X-AppImage-Runtime: dynamic
    X-AppImage-Self-Contained: false
    X-AppImage-Glibc-Required: GLIBC_2.35

electron: {"name":"researchos-desktop","version":"0.4.5","private":true,"description":"ResearcherOS desktop application","main":"main.cjs"}
---
