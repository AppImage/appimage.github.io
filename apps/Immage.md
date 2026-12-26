---
layout: app

permalink: /Immage/
description: "A raw photo editor with familiar panels and sliders"
license: "GPL-3.0-or-later"

icons:
  - Immage/icons/128x128/immage.png

screenshots:
  - Immage/screenshot.png

authors:
  - name: "Rhettus"
    url: "https://github.com/Rhettus"

links:
  - type: GitHub
    url: Rhettus/immage
  - type: Download
    url: https://github.com/Rhettus/immage/releases

desktop:
  Desktop Entry:
    Categories: 
    Exec: immage
    StartupWMClass: immage
    Icon: immage
    Name: Immage
    Terminal: false
    Type: Application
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
    X-AppImage-Payload-License: GPL-3.0

appdata:
  Type: desktop-application
  ID: app.immage.Immage
  Name:
    C: Immage
  Summary:
    C: A raw photo editor with familiar panels and sliders
  Description:
    C: >-
      <p>Immage is a raw photo editor with familiar panels, sliders and shortcuts, powered by darktable. It is for photographers
      who want a straightforward editing workflow, sensible defaults and photos organized in folders rather than an editor&apos;s
      catalog.</p>
  
      <p>A personal, non-commercial project. All builds are alpha, so bugs are expected.</p>
  DeveloperName:
    C: Immage authors
  ProjectLicense: GPL-3.0-or-later
  Categories:
  - Graphics
  - Photography
  Url:
    homepage: https://github.com/Rhettus/immage
    bugtracker: https://github.com/Rhettus/immage/issues
  Launchable:
    desktop-id:
    - Immage.desktop
  ContentRating:
    oars-1.1: {}
---
