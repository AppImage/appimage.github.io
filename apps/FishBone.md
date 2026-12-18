---
layout: app

permalink: /FishBone/
description: "Manage projects, requirements, bugs, releases and local knowledge bases for independent developers."

icons:
  - FishBone/icons/1024x1024/fishbone-desktop-client.png

screenshots:
  - FishBone/screenshot.png

authors:
  - name: "taokoplay"
    url: "https://github.com/taokoplay"

links:
  - type: GitHub
    url: taokoplay/FishBone
  - type: Download
    url: https://github.com/taokoplay/FishBone/releases

desktop:
  Desktop Entry:
    Name: FishBone
    Exec: AppRun --no-sandbox %U
    Terminal: false
    Type: Application
    Icon: fishbone-desktop-client
    StartupWMClass: FishBone
    X-AppImage-Version: 0.20.0
    Comment[zh_CN]: 面向个人开发者的项目管理工作台，管理需求、缺陷、版本和本地知识库。
    Comment: Manage projects, requirements, bugs, releases and local knowledge bases
      for independent developers.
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
    X-AppImage-Glibc-Required: GLIBC_2.34

electron: {"name":"fishbone-desktop-client","productName":"FishBone","version":"0.20.0","description":"FishBone · 个人开发者的项目管理工作台（项目、需求/BUG、版本与 Obsidian 知识库）","author":{"name":"TaokoPlay","email":"83125654@qq.com"},"private":true,"main":"dist/main/main.js","dependencies":{"@dbml/parse":"^13.1.0","@modelcontextprotocol/sdk":"^1.29.0","@tabler/icons":"3.53.0","@tabler/icons-react":"3.53.0","@taokoplay/sdk-node":"file:../TaokoPlay-SDK/TaokoPlay-Node-SDK","better-sqlite3":"^13.2.0","docx-preview":"^0.4.1","electron-updater":"^6.8.11","mermaid":"^12.4.1","pixi.js":"^8.23.0","pptx-preview":"^1.0.7","react":"^19.0.0","react-dom":"^19.0.0","xlsx":"^0.18.5","yaml":"^2.9.1"}}
---
