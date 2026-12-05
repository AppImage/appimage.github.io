---
layout: app

permalink: /learnX/
description: "learnX for Tsinghua Web Learning."

icons:
  - learnX/icons/512x512/learnx.png

screenshots:
  - learnX/screenshot.png

authors:
  - name: "robertying"
    url: "https://github.com/robertying"

links:
  - type: GitHub
    url: robertying/learnX
  - type: Download
    url: https://github.com/robertying/learnX/releases

desktop:
  Desktop Entry:
    Name: learnX
    Exec: AppRun %U
    Terminal: false
    Type: Application
    Icon: learnx
    StartupWMClass: learnx
    X-AppImage-Version: 19.1.0.4564
    Comment: learnX for Tsinghua Web Learning.
    Comment[zh_CN]: 清华大学网络学堂
    Categories: Education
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

electron: {"name":"learnx-electron","productName":"learnX","version":"19.1.0","private":true,"description":"learnX","author":{"name":"Rui Ying","email":"learnX@ruiying.io"},"license":"MIT","type":"module","main":"main.ts","dependencies":{"electron-updater":"6.8.11"},"buildNumber":"4564","updateUrl":"https://mirrors.tuna.tsinghua.edu.cn/github-release/robertying/learnX/LatestRelease/","desktopName":"learnx.desktop","homepage":"https://github.com/robertying/learnX"}
---
