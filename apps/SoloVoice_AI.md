---
layout: app

permalink: /SoloVoice_AI/
description: "Real-time neural target-speaker voice isolation, noise suppression & virtual microphone"
license: "MIT"

icons:
  - SoloVoice_AI/icons/256x256/solovoice-ai.png

screenshots:
  - SoloVoice_AI/screenshot.png

authors:
  - name: "YulianSer"
    url: "https://github.com/YulianSer"

links:
  - type: GitHub
    url: YulianSer/SoloVoice-AI
  - type: Download
    url: https://github.com/YulianSer/SoloVoice-AI/releases

desktop:
  Desktop Entry:
    Type: Application
    Version: 1.0
    Name: SoloVoice AI
    GenericName: AI Microphone Voice Isolation
    GenericName[ru]: ИИ-изоляция голоса микрофона
    Comment: Real-time neural target-speaker voice isolation, noise suppression & virtual
      microphone
    Comment[ru]: Нейросетевая изоляция целевого голоса, шумоподавление и виртуальный
      микрофон в реальном времени
    Exec: AppRun
    TryExec: AppRun
    Icon: solovoice-ai
    Terminal: false
    Categories: AudioVideo
    Keywords: microphone
    StartupNotify: true
    StartupWMClass: SoloVoice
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
    X-AppImage-Glibc-Required: GLIBC_2.27
    X-AppImage-Payload-License: MIT
---
