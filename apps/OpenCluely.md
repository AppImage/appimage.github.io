---
layout: app

permalink: /OpenCluely/
description: "AI Problem Solving Assistant"
license: "MIT"

icons:
  - OpenCluely/icons/128x128/opencluely.png

screenshots:
  - OpenCluely/screenshot.png

authors:
  - name: "TechyCSR"
    url: "https://github.com/TechyCSR"

links:
  - type: GitHub
    url: TechyCSR/OpenCluely
  - type: Download
    url: https://github.com/TechyCSR/OpenCluely/releases

desktop:
  Desktop Entry:
    Name: OpenCluely
    Exec: AppRun --no-sandbox %U
    Terminal: false
    Type: Application
    Icon: opencluely
    StartupWMClass: OpenCluely
    X-AppImage-Version: 1.8.7
    Comment: AI Problem Solving Assistant
    Categories: Utility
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
    X-AppImage-Glibc-Required: GLIBC_2.18
    X-AppImage-Payload-License: MIT

electron: {"name":"opencluely","version":"1.8.7","description":"AI Problem Solving Assistant","main":"main.js","author":{"name":"TechyCSR","email":"info@techycsr.dev","url":"https://techycsr.dev"},"repository":{"type":"git","url":"https://github.com/TechyCSR/OpenCluely"},"license":"ISC","dependencies":{"@fortawesome/fontawesome-free":"^7.2.0","@google/genai":"^2.9.0","dotenv":"^16.3.1","markdown":"^0.5.0","marked":"^15.0.12","microsoft-cognitiveservices-speech-sdk":"^1.40.0","node-record-lpcm16":"^1.0.1","prismjs":"^1.30.0","winston":"^3.17.0","winston-daily-rotate-file":"^4.7.1"}}
---
