---
layout: app

permalink: /JasperEngine/
description: "Build cross-platform 2D/3D games with Lua or C++"
license: "MIT"

icons:
  - JasperEngine/icons/128x128/jasperengine-editor.png

screenshots:
  - JasperEngine/screenshot.png

authors:
  - name: "Arakuma-Studio"
    url: "https://github.com/Arakuma-Studio"

links:
  - type: GitHub
    url: Arakuma-Studio/JasperEngine
  - type: Download
    url: https://github.com/Arakuma-Studio/JasperEngine/releases

desktop:
  Desktop Entry:
    Version: 1.0
    Type: Application
    Name: JasperEngine
    GenericName: Game Engine Editor
    Comment: Build cross-platform 2D/3D games with Lua or C++
    Exec: jasperengine-editor
    Icon: jasperengine-editor
    Terminal: false
    Categories: Development
    Keywords: game
    StartupNotify: true
    StartupWMClass: JasperEngineEditor
  AppImageHub:
    X-AppImage-UpdateInformation: gh-releases-zsync|Arakuma-Studio|JasperEngine|latest|JasperEngine-*-x86_64.AppImage.zsync
    X-AppImage-Signature: 'directory ''/home/runner/.gnupg'' created keybox ''/home/runner/.gnupg/pubring.kbx''
      created [don''t know]: invalid packet (ctb=0a) no signature found the signature
      could not be verified. Please remember that the signature file (.sig or .asc)
      should be the first file given on the command line.'
    X-AppImage-Type: 2
    X-AppImage-Architecture: x86_64
    X-AppImage-Libc: host
    X-AppImage-Runtime: static
    X-AppImage-Self-Contained: false
    X-AppImage-Glibc-Required: GLIBC_2.35
    X-AppImage-Payload-License: MIT
---
