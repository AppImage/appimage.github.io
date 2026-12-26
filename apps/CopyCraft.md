---
layout: app

permalink: /CopyCraft/
description: "CopyCraft 字帖工坊 — 支持汉字、拼音、英文、数学等多种字帖，可导出 PDF/Word。"
license: "MIT"

icons:
  - CopyCraft/icons/1024x1024/copycraft.png

screenshots:
  - CopyCraft/screenshot.png

authors:
  - name: "niyongsheng"
    url: "https://github.com/niyongsheng"

links:
  - type: GitHub
    url: niyongsheng/CopyCraft
  - type: Download
    url: https://github.com/niyongsheng/CopyCraft/releases

desktop:
  Desktop Entry:
    Name: CopyCraft
    Exec: AppRun --no-sandbox %U
    Terminal: false
    Type: Application
    Icon: copycraft
    StartupWMClass: copycraft
    X-AppImage-Version: 0.4.0
    Comment: CopyCraft 字帖工坊 — 支持汉字、拼音、英文、数学等多种字帖，可导出 PDF/Word。
    Categories: Education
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

electron: {"name":"copycraft","private":true,"version":"0.4.0","type":"module","main":"electron/main.cjs","desktopName":"copycraft.desktop","description":"CopyCraft 字帖工坊 — 支持 Web、macOS、Windows 与 Linux 的字帖生成器","author":"CopyCraft","license":"MIT","repository":{"type":"git","url":"git+https://github.com/niyongsheng/CopyCraft.git"},"homepage":"https://copycraft.looplooptech.com/","bugs":{"url":"https://github.com/niyongsheng/CopyCraft/issues"},"dependencies":{"@aptabase/electron":"^0.3.1","@aptabase/web":"^0.5.0","docx":"^9.13.0","electron-updater":"^6.8.11","hanzi-writer":"^3.7.0","html2canvas":"^1.4.1","jspdf":"^4.2.1","lucide-react":"^0.468.0","pinyin-pro":"^3.26.0","react":"^19.0.0","react-dom":"^19.0.0","react-markdown":"^10.1.0","remark-gfm":"^4.0.1","zustand":"^5.0.2"}}
---
