---
layout: app

permalink: /Cortana_Electron/
description: "An Electron app to bring Cortana back to your desktop!"
license: "GPL-3.0"

icons:
  - Cortana_Electron/icons/256x256/cortana-electron.png

screenshots:
  - Cortana_Electron/screenshot.png

authors:
  - name: "SoftBluey"
    url: "https://github.com/SoftBluey"

links:
  - type: GitHub
    url: SoftBluey/Cortana-Electron
  - type: Download
    url: https://github.com/SoftBluey/Cortana-Electron/releases

desktop:
  Desktop Entry:
    Name: Cortana Electron
    Exec: AppRun %U
    Terminal: false
    Type: Application
    Icon: cortana-electron
    StartupWMClass: com.blueysoft.CortanaElectron
    X-AppImage-Version: 9.7.0
    Comment: An Electron app to bring Cortana back to your desktop!
    Categories: Utility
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
    X-AppImage-Payload-License: GPL-3.0

electron: {"name":"cortana-electron","version":"9.7.0","description":"An Electron app to bring Cortana back to your desktop!","main":"main.js","desktopName":"com.blueysoft.CortanaElectron.desktop","homepage":"https://github.com/SoftBluey/Cortana-Electron","author":"BlueySoft","license":"GPL-3.0","engines":{"node":">=22.12.0"},"dependencies":{"@microsoft/dynwinrt":"0.1.0-preview.26","city-timezones":"^1.3.1","gifuct-js":"^2.1.2","node-cpal":"1.0.0","node-edge-tts":"1.2.12","sherpa-onnx-node":"2.0.4","ws":"8.23.4"},"optionalDependencies":{"@microsoft/dynwinrt-codegen":"0.1.0-preview.26","@microsoft/winappcli":"0.9.0"},"overrides":{"node-abi":"4.45.0","@electron/get":{"global-agent":"4.1.11"},"tar":"8.1.12","@electron/asar":"4.3.4","@electron/universal":"3.0.6","glob":"14.0.9","minimatch@>=7":"11.0.21","plist":"5.2.2","semver@>=7":"7.8.6","temp@0.9.4":{"rimraf":"$rimraf"}},"winapp":{"jsBindings":{"additionalWinmds":[{"namespace":"Windows.Media.SpeechRecognition","classes":["SpeechRecognizer","SpeechRecognitionTopicConstraint","SpeechRecognitionListConstraint","SpeechRecognitionResult","SpeechContinuousRecognitionSession","SpeechRecognitionHypothesis"]},{"namespace":"Windows.Media.Control","classes":["GlobalSystemMediaTransportControlsSessionManager","GlobalSystemMediaTransportControlsSession","GlobalSystemMediaTransportControlsSessionPlaybackInfo","GlobalSystemMediaTransportControlsSessionPlaybackControls","GlobalSystemMediaTransportControlsSessionMediaProperties"]},{"namespace":"Windows.ApplicationModel","classes":["AppInfo","AppDisplayInfo"]},{"namespace":"Windows.Storage.Streams","classes":["IRandomAccessStreamReference","IRandomAccessStreamWithContentType","DataReader"]},{"namespace":"Windows.Security.Cryptography","classes":["CryptographicBuffer"]}],"additionalRefs":[]}},"imports":{"#winapp/bindings":{"types":"./.winapp/bindings/index.d.ts","import":"./.winapp/bindings/index.mjs","require":"./.winapp/bindings/index.js","default":"./.winapp/bindings/index.js"},"#winapp/bindings/*":{"types":"./.winapp/bindings/*.d.ts","default":"./.winapp/bindings/*.js"}},"allowScripts":{"@microsoft/winappcli@0.9.0":true,"electron-winstaller@5.4.0":true}}
---
