---
layout: app

permalink: /Doxa/
description: "See who AI recommends, inspect the sources, and make a better case for your brand."
license: "MIT"

icons:
  - Doxa/icons/scalable/doxa-desktop.svg

screenshots:
  - Doxa/screenshot.png

authors:
  - name: "maximally0"
    url: "https://github.com/maximally0"

links:
  - type: GitHub
    url: maximally0/doxa
  - type: Download
    url: https://github.com/maximally0/doxa/releases

desktop:
  Desktop Entry:
    Name: Doxa
    Exec: AppRun %U
    Terminal: false
    Type: Application
    Icon: doxa-desktop
    StartupWMClass: doxa
    X-AppImage-Version: 0.1.0
    Comment: See who AI recommends, inspect the sources, and make a better case for
      your brand.
    Categories: Office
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
    X-AppImage-Glibc-Required: GLIBC_2.25
    X-AppImage-Payload-License: MIT

electron: {"name":"@paramam/doxa","version":"0.1.0","productName":"Doxa","desktopName":"doxa.desktop","repository":{"type":"git","url":"https://github.com/maximally0/doxa.git"},"description":"See who AI recommends, inspect the sources, and make a better case for your brand.","homepage":"https://one.paramam.works/doxa","private":true,"author":"Paramam One","license":"MIT","type":"module","main":"desktop/main.cjs","files":["cli","public/fonts","public/third-party-licenses.txt","public/art/visibility-sm.webp","extension","server","lib","skills","sdk","app/model.ts","examples","dist","THIRD_PARTY_NOTICES.md","PRIVACY.md","SECURITY.md"],"bin":{"doxa":"cli/doxa.mjs"},"engines":{"node":">=24.14.0"},"dependencies":{"@modelcontextprotocol/sdk":"1.32.3","csv-parse":"7.0.3","htmlparser2":"12.0.0","ipaddr.js":"2.5.0","robots-parser":"3.1.3","zod":"4.6.7"},"overrides":{"minimatch@^9 || ^10":"11.0.31","semver@^7":"7.8.6","tar@^7":"8.2.3"}}
---
