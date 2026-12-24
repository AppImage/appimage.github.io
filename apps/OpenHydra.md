---
layout: app

permalink: /OpenHydra/
description: "Share your machine's inference engines and use the OpenHydra network."

icons:
  - OpenHydra/icons/128x128/openhydra-desktop.png

screenshots:
  - OpenHydra/screenshot.png

authors:
  - name: "samtroberts"
    url: "https://github.com/samtroberts"

links:
  - type: GitHub
    url: samtroberts/openhydra
  - type: Download
    url: https://github.com/samtroberts/openhydra/releases

desktop:
  Desktop Entry:
    Type: Application
    Name: OpenHydra
    Comment: Share your machine's inference engines and use the OpenHydra network.
    Exec: openhydra-desktop %U
    Icon: openhydra-desktop
    Categories: Utility
    MimeType: application/x-openhydra+json
    Terminal: false
    StartupWMClass: OpenHydra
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
    X-AppImage-Glibc-Required: GLIBC_2.35
---
