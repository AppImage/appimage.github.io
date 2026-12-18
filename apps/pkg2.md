---
layout: app

permalink: /pkg2/
description: "Convert existing binary packages into AppImaegs"
license: "MIT"

icons:
  - pkg2/icons/128x128/appimagetool.png

screenshots:
  - pkg2/screenshot.png

authors:
  - name: "AppImageCommunity"
    url: "https://github.com/AppImageCommunity"

links:
  - type: GitHub
    url: AppImageCommunity/pkg2appimage
  - type: Download
    url: https://github.com/AppImageCommunity/pkg2appimage/releases

desktop:
  Desktop Entry:
    Type: Application
    Name: pkg2appimage
    Exec: pkg2appimage
    Comment: Create AppImages from Debian/Ubuntu repositories
    Icon: appimagetool
    Categories: Development
    Terminal: true
    X-AppImage-Version: 1eceb30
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
    X-AppImage-Glibc-Required: GLIBC_2.30
    X-AppImage-Payload-License: MIT

appdata:
  Type: desktop-application
  ID: pkg2appimage.desktop
  Name:
    C: pkg2appimage
  Summary:
    C: Convert existing binary packages into AppImaegs
  Description:
    C: >-
      <p>pkg2appimage is a tool that lets you generate AppImage files from existing packages. An AppImage
            is a self-running bundle that contains an application and everything
            it needs to run that cannot reasonably expected to be part of each target system.</p>
      <p>This can include libraries that are not commonly available on target systems,
            resources such as translations, icons, fonts, and other auxiliary files.
            pkg2appimage makes it easy to take an existing package (e.g., a deb)
            and turn it into an AppImage.</p>
  ProjectGroup: AppImage
  ProjectLicense: MIT
  Url:
    homepage: https://github.com/AppImage/pkg2appimage
  Provides:
    binaries:
    - pkg2appimage
---
