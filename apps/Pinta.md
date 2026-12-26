---
layout: app

permalink: /Pinta/
description: "Easily create and edit images"
license: "MIT"

icons:
  - Pinta/icons/scalable/com.github.PintaProject.Pinta.svg

screenshots:
  - Pinta/screenshot.png

authors:
  - name: "pkgforge-dev"
    url: "https://github.com/pkgforge-dev"

links:
  - type: GitHub
    url: pkgforge-dev/Pinta-AppImage
  - type: Download
    url: https://github.com/pkgforge-dev/Pinta-AppImage/releases

desktop:
  Desktop Entry:
    Version: 1.0
    Name: Pinta
    Comment: Easily create and edit images
    GenericName: Image Editor
    X-GNOME-FullName: Pinta Image Editor
    TryExec: pinta
    Exec: pinta %F
    Icon: com.github.PintaProject.Pinta
    StartupNotify: false
    StartupWMClass: Pinta.anylinux
    Terminal: false
    Type: Application
    Categories: Graphics
    Keywords: draw
    MimeType: image/bmp
    X-AppImage-Name: Pinta
    X-AppImage-Version: 3.1.2
    X-AppImage-Arch: x86_64
  AppImageHub:
    X-AppImage-UpdateInformation: gh-releases-zsync|pkgforge-dev|Pinta-AppImage|latest|*x86_64.AppImage.zsync
    X-AppImage-Signature: 'directory ''/home/runner/.gnupg'' created keybox ''/home/runner/.gnupg/pubring.kbx''
      created [don''t know]: invalid packet (ctb=0a) no signature found the signature
      could not be verified. Please remember that the signature file (.sig or .asc)
      should be the first file given on the command line.'
    X-AppImage-Type: 2
    X-AppImage-Architecture: x86_64
    X-AppImage-Libc: bundled
    X-AppImage-Runtime: static
    X-AppImage-Self-Contained: true
    X-AppImage-Payload-License: MIT
---
