---
layout: app

permalink: /LZ_Multicam_Planner/
description: "LZ Multicam Planner – broadcast camera & lens planning: FOV/DoF calculator, 2D/3D venue planner, dynamic preview"

icons:
  - LZ_Multicam_Planner/icons/1024x1024/lz-multicam-planner.png

screenshots:
  - LZ_Multicam_Planner/screenshot.png

authors:
  - name: "larszu"
    url: "https://github.com/larszu"

links:
  - type: GitHub
    url: larszu/lz-multicam-planner
  - type: Download
    url: https://github.com/larszu/lz-multicam-planner/releases

desktop:
  Desktop Entry:
    Name: LZ Multicam Planner
    Exec: AppRun --no-sandbox %U
    Terminal: false
    Type: Application
    Icon: lz-multicam-planner
    StartupWMClass: LZ Multicam Planner
    X-AppImage-Version: 4.16.10
    Comment: 'LZ Multicam Planner – broadcast camera & lens planning: FOV/DoF calculator,
      2D/3D venue planner, dynamic preview'
    Categories: AudioVideo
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

electron: {"name":"multicam-planner","private":true,"avplan":{"sourceLanguage":"en"},"version":"4.16.10","description":"LZ Multicam Planner – broadcast camera & lens planning: FOV/DoF calculator, 2D/3D venue planner, dynamic preview","main":"electron/main.cjs","type":"module","dependencies":{"@modelcontextprotocol/sdk":"^1.32.2","@react-three/drei":"^10.7.7","@react-three/fiber":"^9.6.1","atem-connection":"^3.10.3","flexlayout-react":"^0.9.1","konva":"^10.3.0","pdfjs-dist":"^6.0.227","react":"^19.2.7","react-dom":"^19.2.7","react-icons":"^5.6.0","react-konva":"^19.2.5","suncalc":"^1.9.0","three":"^0.185.0","troika-three-text":"^0.52.4","uqr":"^0.1.3","zod":"^4.6.7","zustand":"^5.0.14"},"license":"UNLICENSED","overrides":{"tar":"^8.0.2","node-gyp":"^13.2.0"}}
---
