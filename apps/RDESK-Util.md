---
layout: app

permalink: /RDESK-Util/
description: "A simple and modern GUI for remote desktop administration over the LAN"
license: "MIT"

icons:
  - RDESK-Util/icons/1024x1024/rdesk-util.png
screenshots:
- https://raw.githubusercontent.com/mijocecr/mijocecr/main/assets/rdesk-util.png

authors:
  - name: "mijocecr"
    url: "https://github.com/mijocecr"

links:
  - type: GitHub
    url: mijocecr/rdesk-util
  - type: Download
    url: https://github.com/mijocecr/rdesk-util/releases

desktop:
  Desktop Entry:
    Name: RDESK Util
    GenericName: Remote Desktop
    Comment: Remote desktop administration over the LAN
    Exec: rdesk-util
    Icon: rdesk-util
    Terminal: false
    Type: Application
    Categories: Network
    Keywords: remote
  AppImageHub:
    X-AppImage-UpdateInformation: gh-releases-zsync|mijocecr|rdesk-util|latest|RDESK_Util-*-x86_64.AppImage.zsync
    X-AppImage-Signature: 'directory ''/home/runner/.gnupg'' created keybox ''/home/runner/.gnupg/pubring.kbx''
      created [don''t know]: invalid packet (ctb=0a) no signature found the signature
      could not be verified. Please remember that the signature file (.sig or .asc)
      should be the first file given on the command line.'
    X-AppImage-Type: 2
    X-AppImage-Architecture: x86_64
    X-AppImage-Libc: host
    X-AppImage-Runtime: static
    X-AppImage-Self-Contained: false
    X-AppImage-Glibc-Required: GLIBC_2.34
    X-AppImage-Payload-License: MIT

appdata:
  Type: desktop-application
  ID: io.github.mijocecr.RdeskUtil
  Name:
    C: RDESK Util
  Summary:
    C: A simple and modern GUI for remote desktop administration over the LAN
  Description:
    C: >-
      <p>RDESK Util remotely controls a Linux desktop over the LAN. The controlled
            machine shares its screen through the Wayland portal and receives mouse
            and keyboard input through libei; the controlling machine displays the
            video stream and sends input over the local network.</p>
  ProjectLicense: MIT
  Categories:
  - Utility
  - Network
  Url:
    homepage: https://github.com/mijocecr/rdesk-util
    bugtracker: https://github.com/mijocecr/rdesk-util/issues
  Launchable:
    desktop-id:
    - io.github.mijocecr.RdeskUtil.desktop
  Provides:
    binaries:
    - RDESK-Util
  Screenshots:
  - default: true
    caption:
      C: RDESK Util main window
    thumbnails: []
    source-image:
      url: https://raw.githubusercontent.com/mijocecr/mijocecr/main/assets/rdesk-util.png
      lang: C
  Releases:
  - version: 1.2.2
    unix-timestamp: 1797811200
  - version: 1.2.1
    unix-timestamp: 1796774400
  - version: 1.2.0
    unix-timestamp: 1796169600
  - version: '1.0'
    unix-timestamp: 1795910400
  ContentRating:
    oars-1.1: {}
---
