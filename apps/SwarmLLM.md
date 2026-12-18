---
layout: app

permalink: /SwarmLLM/
description: "Run AI models with other computers; the dashboard opens in your browser"
license: "Apache-2.0"

icons:
  - SwarmLLM/icons/256x256/swarmllm.png

screenshots:
  - SwarmLLM/screenshot.png

authors:
  - name: "enapt"
    url: "https://github.com/enapt"

links:
  - type: GitHub
    url: enapt/SwarmLLM
  - type: Download
    url: https://github.com/enapt/SwarmLLM/releases

desktop:
  Desktop Entry:
    Type: Application
    Name: SwarmLLM
    GenericName: AI models shared between computers
    Comment: Run AI models with other computers
    Exec: swarmllm
    Icon: swarmllm
    Terminal: true
    Categories: Network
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
---
