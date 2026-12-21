---
layout: app

permalink: /SAMBA_Util/
description: "A simple and modern GUI for managing Samba"
license: "MIT"

icons:
  - SAMBA_Util/icons/1024x1024/samba-util.png

screenshots:
  - SAMBA_Util/screenshot.png

authors:
  - name: "mijocecr"
    url: "https://github.com/mijocecr"

links:
  - type: GitHub
    url: mijocecr/samba-util
  - type: Download
    url: https://github.com/mijocecr/samba-util/releases

desktop:
  Desktop Entry:
    Name: SAMBA Util
    GenericName: Samba Manager
    Comment: Manage Samba shares, users and configuration
    Exec: samba-util
    Icon: samba-util
    Terminal: false
    Type: Application
    Categories: System
    Keywords: samba
  AppImageHub:
    X-AppImage-UpdateInformation: gh-releases-zsync|mijocecr|samba-util|latest|SAMBA_Util-*-x86_64.AppImage.zsync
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
  ID: io.github.mijocecr.SambaUtil
  Name:
    C: SAMBA Util
  Summary:
    C: A simple and modern GUI for managing Samba
  Description:
    C: >-
      <p>SAMBA Util is a graphical application to configure and manage Samba:
            shared folders, users, printing and the global Samba configuration,
            without editing smb.conf by hand.</p>
  ProjectLicense: MIT
  Categories:
  - Utility
  Url:
    homepage: https://github.com/mijocecr/samba-util
    bugtracker: https://github.com/mijocecr/samba-util/issues
  Launchable:
    desktop-id:
    - io.github.mijocecr.SambaUtil.desktop
  Provides:
    binaries:
    - SAMBA-Util
  Releases:
  - version: 4.6.5
    unix-timestamp: 1797292800
  - version: 4.6.4
    unix-timestamp: 1796774400
  - version: 4.6.3
    unix-timestamp: 1796774400
  - version: 4.6.2
    unix-timestamp: 1796688000
  - version: 4.6.1
    unix-timestamp: 1795305600
  - version: 4.6.0
    unix-timestamp: 1795046400
  - version: 4.5.0
    unix-timestamp: 1794960000
  - version: 4.4.0
    unix-timestamp: 1794960000
  - version: 4.3.0
    unix-timestamp: 1794787200
  ContentRating:
    oars-1.1: {}
---
