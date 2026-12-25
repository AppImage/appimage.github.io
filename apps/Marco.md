---
layout: app

permalink: /Marco/
description: "View local images and copy their text"
license: "MIT"

icons:
  - Marco/icons/scalable/io.github.javicordero.marco.svg

screenshots:
  - Marco/screenshot.png

authors:
  - name: "javicordero"
    url: "https://github.com/javicordero"

links:
  - type: GitHub
    url: javicordero/marco
  - type: Download
    url: https://github.com/javicordero/marco/releases

desktop:
  Desktop Entry:
    Type: Application
    Name: Marco
    GenericName: Image Viewer
    GenericName[es]: Visor de imágenes
    Comment: View local images and copy their text
    Comment[es]: Ver imágenes locales y copiar su texto
    Exec: marco
    Icon: io.github.javicordero.marco
    Terminal: false
    Categories: Graphics
    Keywords: image
    Keywords[es]: imagen
    MimeType: image/png
    StartupNotify: true
    StartupWMClass: io.github.javicordero.marco
  AppImageHub:
    X-AppImage-UpdateInformation: gh-releases-zsync|javicordero|marco|latest|Marco-*-x86_64.AppImage.zsync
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
