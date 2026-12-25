---
layout: app

permalink: /godcli/
description: "Your agents. Your memory. Your machine."
license: "MIT"

icons:
  - godcli/icons/1024x1024/linkit-ai.png

screenshots:
  - godcli/screenshot.png

authors:
  - name: "soumith-64"
    url: "https://github.com/soumith-64"

links:
  - type: GitHub
    url: soumith-64/godcli
  - type: Download
    url: https://github.com/soumith-64/godcli/releases

desktop:
  Desktop Entry:
    Name: Linkit AI
    Exec: AppRun %U
    Terminal: false
    Type: Application
    Icon: linkit-ai
    StartupWMClass: linkit-ai
    X-AppImage-Version: 0.8.4
    Comment: Your agents. Your memory. Your machine.
    Categories: Development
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

electron: {"name":"linkit-ai","productName":"Linkit AI","version":"0.8.4","private":true,"desktopName":"linkit-ai.desktop","homepage":"https://github.com/soumith-64/godcli","description":"Your agents. Your memory. Your machine.","author":"Linkit AI","license":"MIT","main":"out/main/index.js","type":"module","dependencies":{"@anthropic-ai/claude-agent-sdk":"^0.3.358","@anthropic-ai/sdk":"^1.25.0","@modelcontextprotocol/sdk":"^1.32.3","@tesseract.js-data/eng":"^1.0.0","fflate":"^0.8.4","heic-convert":"^2.1.0","node-pty":"^1.1.0","pdfjs-dist":"^6.5.438","sherpa-onnx":"^2.0.4","tesseract.js":"^7.0.0","zod":"^4.6.7"},"engines":{"node":">=22.12"},"overrides":{"monaco-editor":{"dompurify":"^3.5.2"}}}
---
