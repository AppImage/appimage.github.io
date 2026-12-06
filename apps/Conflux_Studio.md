---
layout: app

permalink: /Conflux_Studio/
description: "Graphic IDE for Conflux smart contract development"
license: "GPL-3.0"

icons:
  - Conflux_Studio/icons/1024x1024/conflux-studio.png

screenshots:
  - Conflux_Studio/screenshot.png

authors:
  - name: "ObsidianLabs"
    url: "https://github.com/ObsidianLabs"

links:
  - type: GitHub
    url: ObsidianLabs/ConfluxStudio
  - type: Download
    url: https://github.com/ObsidianLabs/ConfluxStudio/releases

desktop:
  Desktop Entry:
    Name: Conflux Studio
    Exec: AppRun --no-sandbox %U
    Terminal: false
    Type: Application
    Icon: conflux-studio
    StartupWMClass: Conflux Studio
    X-AppImage-Version: 0.19.1
    Comment: Graphic IDE for Conflux smart contract development
    Categories: Development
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
    X-AppImage-Glibc-Required: GLIBC_2.17
    X-AppImage-Payload-License: GPL-3.0

electron: {"name":"conflux-studio","description":"Graphic IDE for Conflux smart contract development","version":"0.19.1","author":{"name":"Phil Li","email":"phil.li@obsidians.io","url":"https://obsidians.io"},"license":"GPL-3.0","private":true,"homepage":"./","main":"build/main/index.js","engines":{"node":"16"},"dependencies":{"crypto-browserify":"^3.12.0","fs-extra":"^9.1.0","immutable":"^4.0.0","js-conflux-sdk":"^2.0.2","keytar":"^7.4.0","monaco-ace-tokenizer":"^0.2.1","node-pty":"0.10.0","prettier":"^2.2.1","prettier-plugin-solidity":"1.0.0-beta.10","socket.io-client":"^2.4.0","solhint":"ObsidianLabs/solhint#obsidians","solium":"ObsidianLabs/Ethlint","solparse-exp-jb":"ObsidianLabs/solparse","strip-ansi":"^6.0.0","trash":"^7.0.0"},"resolutions":{"@solidity-parser/parser":"^0.12.1","node-abi":"3.5.0","node-sass":"npm:sass","electron-builder":"^23.0.3","react-highlight":"^0.13.0"},"workspaces":["../electron-components/packages/*","../eth-components/packages/*","../conflux-components/packages/*"],"browserslist":{"production":[">0.2%","not dead","not op_mini all"],"development":[]}}
---
