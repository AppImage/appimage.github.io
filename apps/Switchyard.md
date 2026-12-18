---
layout: app

permalink: /Switchyard/
description: "Switchyard staffs your company with AI agents organised the way a real one is."

icons:
  - Switchyard/icons/1024x1024/switchyard.png

screenshots:
  - Switchyard/screenshot.png

authors:
  - name: "mercurial-systems"
    url: "https://github.com/mercurial-systems"

links:
  - type: GitHub
    url: mercurial-systems/switchyard
  - type: Download
    url: https://github.com/mercurial-systems/switchyard/releases

desktop:
  Desktop Entry:
    Name: Switchyard
    Exec: AppRun --no-sandbox %U
    Terminal: false
    Type: Application
    Icon: switchyard
    StartupWMClass: Switchyard
    X-AppImage-Version: 1.0.0
    Comment: Switchyard staffs your company with AI agents organised the way a real
      one is.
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
    X-AppImage-Glibc-Required: GLIBC_2.38

electron: {"name":"switchyard","private":true,"version":"1.0.0","type":"module","description":"Switchyard: a company of AI agents, organised like a real one, on your own computer.","main":"electron/main.cjs","dependencies":{"clsx":"2.1.1","lucide-react":"1.29.0","marked":"^16.0.0","motion":"12.43.0","react":"19.3.0","react-dom":"19.3.0","tailwind-merge":"3.6.0","three":"0.187.0"},"author":"Mercurial Systems","homepage":"https://switchyard.verity.dev"}
---
