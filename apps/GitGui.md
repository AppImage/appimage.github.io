---
layout: app

permalink: /GitGui/
description: "A desktop workspace for Git repositories"
license: "AGPL-3.0"

icons:
  - GitGui/icons/512x512/gitgui.png

screenshots:
  - GitGui/screenshot.png

authors:
  - name: "wizrd969"
    url: "https://github.com/wizrd969"

links:
  - type: GitHub
    url: wizrd969/gitgui
  - type: Download
    url: https://github.com/wizrd969/gitgui/releases

desktop:
  Desktop Entry:
    Type: Application
    Name: GitGui
    Comment: A desktop workspace for Git repositories
    Exec: GitGui
    Icon: gitgui
    Terminal: false
    Categories: Development
    StartupWMClass: gitgui
  AppImageHub:
    X-AppImage-Signature: 'directory ''/home/runner/.gnupg'' created keybox ''/home/runner/.gnupg/pubring.kbx''
      created [don''t know]: invalid packet (ctb=0a) no signature found the signature
      could not be verified. Please remember that the signature file (.sig or .asc)
      should be the first file given on the command line.'
    X-AppImage-Type: 2
    X-AppImage-Architecture: x86_64
    X-AppImage-Libc: bundled
    X-AppImage-Runtime: static
    X-AppImage-Self-Contained: true
    X-AppImage-Payload-License: AGPL-3.0
---
