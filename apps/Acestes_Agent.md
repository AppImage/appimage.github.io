---
layout: app

permalink: /Acestes_Agent/
description: "Acestes Agent - an agentic desktop workspace with persistent memory, local file access and SSH sessions. Forked from CloudTerm."

icons:
  - Acestes_Agent/icons/1024x1024/acestes-agent.png

screenshots:
  - Acestes_Agent/screenshot.png

authors:
  - name: "BradPerbs"
    url: "https://github.com/BradPerbs"

links:
  - type: GitHub
    url: BradPerbs/acestes-agent
  - type: Download
    url: https://github.com/BradPerbs/acestes-agent/releases

desktop:
  Desktop Entry:
    Name: Acestes Agent
    Exec: AppRun --no-sandbox %U
    Terminal: false
    Type: Application
    Icon: acestes-agent
    StartupWMClass: Acestes Agent
    X-AppImage-Version: 3.4.9
    Categories: Development
    Keywords: ssh
    Comment: Acestes Agent - an agentic desktop workspace with persistent memory, local
      file access and SSH sessions. Forked from CloudTerm.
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
    X-AppImage-Glibc-Required: GLIBC_2.42

electron: {"name":"acestes-agent","version":"3.4.9","description":"Acestes Agent - an agentic desktop workspace with persistent memory, local file access and SSH sessions. Forked from CloudTerm.","main":"src/main/main.js","author":"Acestes","license":"SEE LICENSE IN LICENSE","dependencies":{"@anthropic-ai/claude-agent-sdk":"^0.3.220","@fontsource/inter":"^5.3.0","@fontsource/jetbrains-mono":"^5.3.0","@huggingface/transformers":"^4.2.0","@lydell/node-pty":"1.2.0-beta.15","@modelcontextprotocol/sdk":"^1.30.0","@openai/codex-sdk":"^0.146.0","@opencode-ai/sdk":"^1.18.10","@xterm/addon-fit":"^0.9.0","@xterm/addon-search":"^0.15.0","@xterm/addon-web-links":"^0.11.0","@xterm/addon-webgl":"^0.18.0","@xterm/xterm":"^5.4.0","croner":"^10.0.1","cross-spawn":"^7.0.6","electron-updater":"^6.8.9","fflate":"^0.8.3","gsap":"^3.15.0","hugeicons-react":"^0.4.0","pdfjs-dist":"^6.4.299","react":"^18.2.0","react-dom":"^18.2.0","react-hot-toast":"^2.6.0","serialport":"^12.0.0","sherpa-onnx-node":"^1.13.8","ssh2":"^1.15.0","zod":"^4.0.0"}}
---
