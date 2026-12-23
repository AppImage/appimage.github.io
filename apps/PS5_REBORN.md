---
layout: app

permalink: /PS5_REBORN/
description: "PS5 REBORN — native PSN features (messaging, voice, friends, Welcome Hub) for a jailbroken PS5, plus a Windows companion and local PS5 relay."

icons:
  - PS5_REBORN/icons/1024x1024/ps5-reborn.png

screenshots:
  - PS5_REBORN/screenshot.png

authors:
  - name: "manchildtechnologies-ui"
    url: "https://github.com/manchildtechnologies-ui"

links:
  - type: GitHub
    url: manchildtechnologies-ui/PS5-REBORN
  - type: Download
    url: https://github.com/manchildtechnologies-ui/PS5-REBORN/releases

desktop:
  Desktop Entry:
    Name: PS5 REBORN
    Exec: AppRun --no-sandbox %U
    Terminal: false
    Type: Application
    Icon: ps5-reborn
    StartupWMClass: PS5 REBORN
    X-AppImage-Version: 1.1.2
    Comment: PS5 REBORN — native PSN features (messaging, voice, friends, Welcome Hub)
      for a jailbroken PS5, plus a Windows companion and local PS5 relay.
    Categories: Network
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

electron: {"name":"@ps5-explorer/psn-app","version":"1.1.2","private":true,"author":"Vintendo (MANCHILD TECHNOLOGIES)","description":"PS5 REBORN — native PSN features (messaging, voice, friends, Welcome Hub) for a jailbroken PS5, plus a Windows companion and local PS5 relay.","main":"dist/main.js","dependencies":{"entities":"^6.0.1","fast-xml-parser":"^4.5.1"}}
---
