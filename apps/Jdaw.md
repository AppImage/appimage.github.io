---
layout: app

permalink: /Jdaw/
description: "Manage Wine, yabridge and DAWs in a portable environment"
license: "BSD-3-Clause"

icons:
  - Jdaw/icons/scalable/jdaw-capsule.svg

screenshots:
  - Jdaw/screenshot.png

authors:
  - name: "javiercplus"
    url: "https://github.com/javiercplus"

links:
  - type: GitHub
    url: javiercplus/jdaw-capsule
  - type: Download
    url: https://github.com/javiercplus/jdaw-capsule/releases

desktop:
  Desktop Entry:
    Type: Application
    Name: JDAW Capsule
    GenericName: Linux Music Production Environment Manager
    Comment: Manage Wine, yabridge and DAWs in a portable environment
    Exec: jdaw-capsule-gui
    Icon: jdaw-capsule
    Terminal: false
    Categories: AudioVideo
    Keywords: DAW
    StartupNotify: true
    StartupWMClass: jdaw-capsule-gui
    X-AppImage-Name: JDAW_Capsule
    X-AppImage-Version: UNKNOWN
    X-AppImage-Arch: x86_64
  AppImageHub:
    X-AppImage-UpdateInformation: gh-releases-zsync|javiercplus|jdaw-capsule|latest|jdaw-capsule-x86_64.AppImage.zsync
    X-AppImage-Signature: 'directory ''/home/runner/.gnupg'' created keybox ''/home/runner/.gnupg/pubring.kbx''
      created [don''t know]: invalid packet (ctb=0a) no signature found the signature
      could not be verified. Please remember that the signature file (.sig or .asc)
      should be the first file given on the command line.'
    X-AppImage-Type: 2
    X-AppImage-Architecture: x86_64
    X-AppImage-Libc: bundled
    X-AppImage-Runtime: static
    X-AppImage-Self-Contained: true
    X-AppImage-Payload-License: BSD-3-Clause
---
