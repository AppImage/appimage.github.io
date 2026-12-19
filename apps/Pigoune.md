---
layout: app

permalink: /Pigoune/
description: "Organize, find and reuse your icons, logos and illustrations"
license: "GPL-3.0-or-later AND MIT AND OFL-1.1"

icons:
  - Pigoune/icons/128x128/io.github.gor3pig.Pigoune.png
screenshots:
- https://raw.githubusercontent.com/Gor3pig/Pigoune/v3.6.4/data/screenshots/01.png

authors:
  - name: "Gor3pig"
    url: "https://github.com/Gor3pig"

links:
  - type: GitHub
    url: Gor3pig/Pigoune
  - type: Download
    url: https://github.com/Gor3pig/Pigoune/releases

desktop:
  Desktop Entry:
    X-AppImage-Name: Pigoune
    X-AppImage-Version: 3.6.4
    X-AppImage-Arch: x86_64
    X-AppImage-Homepage: https://github.com/Gor3pig/Pigoune
    X-AppImage-UpdateURL: https://github.com/Gor3pig/Pigoune
    Type: Application
    Name[fr]: Pigoune
    Name: Pigoune
    Comment[fr]: Rangez, retrouvez et réutilisez vos icônes, logos et illustrations
    Comment: Organize, find and reuse your icons, logos and illustrations
    Exec: pigoune %F
    Icon: io.github.gor3pig.Pigoune
    Terminal: false
    DBusActivatable: true
    StartupNotify: true
    Categories: Graphics
    Keywords[fr]: icônes
    Keywords: icons
    MimeType: image/svg+xml
    Actions: capture
  Desktop Action capture:
    Name[fr]: Faire une capture d’écran
    Name: Take a Screenshot
    Exec: pigoune --capture
  AppImageHub:
    X-AppImage-UpdateInformation: gh-releases-zsync|Gor3pig|Pigoune|latest|Pigoune-*-x86_64.AppImage.zsync
    X-AppImage-Signature: 'directory ''/home/runner/.gnupg'' created keybox ''/home/runner/.gnupg/pubring.kbx''
      created [don''t know]: invalid packet (ctb=0a) no signature found the signature
      could not be verified. Please remember that the signature file (.sig or .asc)
      should be the first file given on the command line.'
    X-AppImage-Type: 2
    X-AppImage-Architecture: x86_64
    X-AppImage-Libc: bundled
    X-AppImage-Runtime: static
    X-AppImage-Self-Contained: true
    X-AppImage-Payload-License: GPL-3.0
---
