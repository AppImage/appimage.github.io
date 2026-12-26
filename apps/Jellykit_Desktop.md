---
layout: app

permalink: /Jellykit_Desktop/
description: "Opens the free tools of jellykit.site in a desktop window and keeps a copy of them on the computer, so that the tools also work without a connection."
license: "MIT"

icons:
  - Jellykit_Desktop/icons/1024x1024/jellykit-desktop.png

screenshots:
  - Jellykit_Desktop/screenshot.png

authors:
  - name: "gopalinternship-unibasel"
    url: "https://github.com/gopalinternship-unibasel"

links:
  - type: GitHub
    url: gopalinternship-unibasel/jellykit-desktop
  - type: Download
    url: https://github.com/gopalinternship-unibasel/jellykit-desktop/releases

desktop:
  Desktop Entry:
    Name: Jellykit Desktop
    Exec: AppRun %U
    Terminal: false
    Type: Application
    Icon: jellykit-desktop
    StartupWMClass: jellykit-desktop
    X-AppImage-Version: 1.5.0
    Comment: Opens the free tools of jellykit.site in a desktop window and keeps a copy
      of them on the computer, so that the tools also work without a connection.
    MimeType: application/pdf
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
    X-AppImage-Glibc-Required: GLIBC_2.25
    X-AppImage-Payload-License: MIT

electron: {"name":"jellykit-desktop","productName":"Jellykit Desktop","version":"1.5.0","description":"Desktop app for the jellykit.site tools, with an offline copy. For Windows, macOS and Linux.","private":true,"type":"module","main":"out/main/index.cjs","author":{"name":"gopalinternship-unibasel","email":"237401192+gopalinternship-unibasel@users.noreply.github.com"},"license":"MIT","homepage":"https://github.com/gopalinternship-unibasel/jellykit-desktop","repository":{"type":"git","url":"https://github.com/gopalinternship-unibasel/jellykit-desktop.git"},"bugs":{"url":"https://github.com/gopalinternship-unibasel/jellykit-desktop/issues"},"desktopName":"jellykit-desktop.desktop","engines":{"node":">=24"}}
---
