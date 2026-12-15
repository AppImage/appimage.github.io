---
layout: app

permalink: /pi-web-ui/
description: "Just open your browser to get all your work done — browser cockpit for AI coding agents (chat, code, files, terminal, Git in one tab)"
license: "MIT"

icons:
  - pi-web-ui/icons/1024x1024/keel-agent.png

screenshots:
  - pi-web-ui/screenshot.png

authors:
  - name: "xing-shuyin"
    url: "https://github.com/xing-shuyin"

links:
  - type: GitHub
    url: xing-shuyin/pi-web-ui
  - type: Download
    url: https://github.com/xing-shuyin/pi-web-ui/releases

desktop:
  Desktop Entry:
    Name: keel
    Exec: AppRun --no-sandbox %U
    Terminal: false
    Type: Application
    Icon: keel-agent
    StartupWMClass: keel
    X-AppImage-Version: 0.134.0
    Comment: Just open your browser to get all your work done — browser cockpit for
      AI coding agents (chat, code, files, terminal, Git in one tab)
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
    X-AppImage-Glibc-Required: GLIBC_2.25
    X-AppImage-Payload-License: MIT

electron: {"name":"keel-agent","version":"0.134.0","description":"Just open your browser to get all your work done — browser cockpit for AI coding agents (chat, code, files, terminal, Git in one tab)","license":"MIT","author":{"name":"xingshuyin","email":"xingshuyin@users.noreply.github.com"},"type":"module","publishConfig":{"access":"public","registry":"https://registry.npmjs.org/"},"bin":{"keel":"bin/keel.mjs","pi-web-ui":"bin/keel.mjs","piwebui":"bin/keel.mjs","pwu":"bin/keel.mjs"},"main":"dist/desktop/main.js","files":["bin/","native/desktop-codec/","scripts/build-native-desktop-codec.mjs","scripts/bundle-native-desktop-codec.mjs","scripts/build-ffmpeg-compat.mjs","scripts/patch-ffmpeg-desktop.mjs","scripts/verify-desktop-codec.mjs","dist/server/","dist/shared/","dist/packages/","dist/keel-engine/","web/dist/","web/public/","themes/","deploy/","extensions/","plugin-sdk/","plugins/catalog.json","plugins/superagent/","docs/device-center.md","docs/group-orchestration.md","docs/hub-upgrade-release-testing.md","docs/device-desktop.md","docs/architecture-plugins.md","CHANGELOG.md","README.md","LICENSE"],"repository":{"type":"git","url":"git+https://github.com/xing-shuyin/keel.git"},"pi":{"extensions":["./extensions"],"image":"https://raw.githubusercontent.com/xing-shuyin/keel/main/assets/chat-prompts.jpeg"},"engines":{"node":">=22.19.0"},"dependencies":{"@earendil-works/pi-mcp":"^1.4.0","compression":"^1.8.2","croner":"^11.1.0","electron-chrome-extensions":"4.10.0","electron-updater":"^6.8.9","express":"^5.2.1","jsqr":"^1.4.0","node-pty":"^1.1.0","ssh2":"^1.17.0","tar":"^8.0.2","undici":"^8.9.0","ws":"^8.21.3","yauzl":"^3.4.0"},"optionalDependencies":{"@crosscopy/clipboard":"0.3.6","@earendil-works/pi-coding-agent":">=1.1.0","@earendil-works/pi-tui":"1.7.0","typebox":"^1.3.34"},"peerDependencies":{"@earendil-works/pi-coding-agent":"*","@earendil-works/pi-tui":"*","typebox":"*"},"peerDependenciesMeta":{"@earendil-works/pi-coding-agent":{"optional":true},"typebox":{"optional":true},"@earendil-works/pi-tui":{"optional":true}},"allowScripts":{"node-pty@1.1.0":true}}
---
