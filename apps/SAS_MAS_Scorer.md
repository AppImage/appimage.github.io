---
layout: app

permalink: /SAS_MAS_Scorer/
description: "SAS Micro Analytic Score Module Scorer Application"
license: "Apache-2.0"

icons:
  - SAS_MAS_Scorer/icons/512x512/mas-scorer.png

screenshots:
  - SAS_MAS_Scorer/screenshot.png

authors:
  - name: "sassoftware"
    url: "https://github.com/sassoftware"

links:
  - type: GitHub
    url: sassoftware/sas-mas-scorer
  - type: Download
    url: https://github.com/sassoftware/sas-mas-scorer/releases

desktop:
  Desktop Entry:
    Name: SAS MAS Scorer
    Exec: AppRun --no-sandbox %U
    Terminal: false
    Type: Application
    Icon: mas-scorer
    StartupWMClass: SAS MAS Scorer
    X-AppImage-Version: 3.2.0
    Comment: SAS Micro Analytic Score Module Scorer Application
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
    X-AppImage-Payload-License: Apache-2.0

electron: {"name":"mas-scorer","version":"3.2.0","description":"SAS Micro Analytic Score Module Scorer Application","type":"module","main":"electron/dist/main.js","dependencies":{"@dagrejs/dagre":"^3.1.4","@sassoftware/sas-auth-browser":"^0.2.0","@xyflow/react":"^12.12.1","axios":"^1.6.0","electron-store":"^8.2.0","hyparquet":"^1.33.2","prismjs":"^1.30.0","react":"^18.2.0","react-dom":"^18.2.0","react-router-dom":"^7.12.0","read-excel-file":"^5.8.7"},"allowScripts":{"esbuild@0.27.2":true,"electron-winstaller":false}}
---
