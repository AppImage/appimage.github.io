---
layout: app

permalink: /CF-Compass/
description: "Practice competitive programming with a local-first workbench"
license: "MIT"

icons:
  - CF-Compass/icons/1538x1529/cf-compass.png
screenshots:
- https://raw.githubusercontent.com/Binah-Dev/cf-compass/ef58752557dde0e4cb041d835a98f19bedf50c64/docs/screenshots/appimage-workbench.png

authors:
  - name: "Binah-Dev"
    url: "https://github.com/Binah-Dev"

links:
  - type: GitHub
    url: Binah-Dev/cf-compass
  - type: Download
    url: https://github.com/Binah-Dev/cf-compass/releases

desktop:
  Desktop Entry:
    Name: CF Compass
    Exec: AppRun %U
    Terminal: false
    Type: Application
    Icon: cf-compass
    StartupWMClass: cf-compass
    X-AppImage-Version: 4.5.1
    Comment: A local-first training, review, and contest analysis companion for OI,
      ICPC, Codeforces, and competitive programmers.
    Categories: Education
  AppImageHub:
    X-AppImage-UpdateInformation: gh-releases-zsync|Binah-Dev|cf-compass|latest|CF-Compass-*-x86_64.AppImage.zsync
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

appdata:
  Type: desktop-application
  ID: com.cfcompass.desktop
  Name:
    C: CF Compass
  Summary:
    C: Practice competitive programming with a local-first workbench
  Description:
    C: >-
      <p>CF Compass is a local-first companion for competitive programming practice. Browse and filter problems, organize study
      plans, review contests, and follow your training progress in one desktop workbench.</p>
  
      <p>The built-in demonstration workspace is available offline. Connect a Codeforces handle when you want to synchronize
      public problem and submission data.</p>
  ProjectLicense: MIT
  Categories:
  - Education
  Url:
    homepage: https://github.com/Binah-Dev/cf-compass
    bugtracker: https://github.com/Binah-Dev/cf-compass/issues
  Launchable:
    desktop-id:
    - cf-compass.desktop
  Screenshots:
  - default: true
    caption:
      C: The main workbench with built-in demonstration data
    thumbnails: []
    source-image:
      url: https://raw.githubusercontent.com/Binah-Dev/cf-compass/ef58752557dde0e4cb041d835a98f19bedf50c64/docs/screenshots/appimage-workbench.png
      width: 1500
      height: 940
      lang: C
  ContentRating:
    oars-1.1: {}

electron: {"name":"cf-compass","desktopName":"cf-compass.desktop","version":"4.5.1","packageManager":"pnpm@11.19.0","private":true,"author":{"name":"CF Compass","email":"310603159+qeffg@users.noreply.github.com"},"license":"MIT","description":"A local-first training, review, and contest analysis companion for OI, ICPC, Codeforces, and competitive programmers.","homepage":"https://github.com/Binah-Dev/cf-compass#readme","bugs":{"url":"https://github.com/Binah-Dev/cf-compass/issues"},"repository":{"type":"git","url":"git+https://github.com/Binah-Dev/cf-compass.git"},"main":"electron/main.cjs","type":"module","dependencies":{"electron-updater":"6.8.9","jsonc-parser":"3.3.1","katex":"0.16.22","lucide-react":"^0.468.0","react":"^19.0.0","react-dom":"^19.0.0"}}
---
