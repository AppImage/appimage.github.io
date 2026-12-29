---
layout: app

permalink: /OpenTerm/
description: "Open-source desktop trading terminal for MetaTrader 5, cTrader, Bybit and Binance accounts, with pro charts, risk-based orders, a trade copier, prop firm guards, a webhook signal API, backtesting and an AI agent."
license: "AGPL-3.0"

icons:
  - OpenTerm/icons/128x128/openterm5.png

screenshots:
  - OpenTerm/screenshot.png

authors:
  - name: "cyenite"
    url: "https://github.com/cyenite"

links:
  - type: GitHub
    url: cyenite/OpenTerm
  - type: Download
    url: https://github.com/cyenite/OpenTerm/releases

desktop:
  Desktop Entry:
    Name: OpenTerm
    Exec: AppRun --no-sandbox %U
    Terminal: false
    Type: Application
    Icon: openterm5
    StartupWMClass: OpenTerm5
    X-AppImage-Version: 2.9.0
    Comment: Open-source desktop trading terminal for MetaTrader 5, cTrader, Bybit and
      Binance accounts, with pro charts, risk-based orders, a trade copier, prop firm
      guards, a webhook signal API, backtesting and an AI agent.
    MimeType: x-scheme-handler/openterm5
    Categories: Office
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
    X-AppImage-Payload-License: AGPL-3.0

electron: {"name":"openterm5","productName":"OpenTerm","desktopName":"openterm5.desktop","version":"2.9.0","description":"Open-source desktop trading terminal for MetaTrader 5, cTrader, Bybit and Binance accounts, with pro charts, risk-based orders, a trade copier, prop firm guards, a webhook signal API, backtesting and an AI agent.","homepage":"https://github.com/cyenite/OpenTerm#readme","bugs":{"url":"https://github.com/cyenite/OpenTerm/issues"},"repository":{"type":"git","url":"git+https://github.com/cyenite/OpenTerm.git"},"author":"The OpenTerm contributors","license":"AGPL-3.0-only","private":true,"engines":{"node":">=22.12"},"main":"dist-electron/electron/main.js","dependencies":{"electron-updater":"6.8.11","react":"19.3.1","react-dom":"19.3.1","ws":"8.23.4"}}
---
