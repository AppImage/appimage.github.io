---
layout: app

permalink: /ISCSI-Util/
description: "A simple and modern GUI for managing iSCSI"
license: "MIT"

icons:
  - ISCSI-Util/icons/1024x1024/iscsi-util.png

screenshots:
  - ISCSI-Util/screenshot.png

authors:
  - name: "mijocecr"
    url: "https://github.com/mijocecr"

links:
  - type: GitHub
    url: mijocecr/iscsi-util
  - type: Download
    url: https://github.com/mijocecr/iscsi-util/releases

desktop:
  Desktop Entry:
    Name: iSCSI Util
    GenericName: iSCSI Manager
    Comment: Manage iSCSI targets, sessions and CHAP authentication
    Exec: iscsi-util
    Icon: iscsi-util
    Terminal: false
    Type: Application
    Categories: System
    Keywords: iscsi
  AppImageHub:
    X-AppImage-UpdateInformation: gh-releases-zsync|mijocecr|iscsi-util|latest|iSCSI_Util-*-x86_64.AppImage.zsync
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
  ID: io.github.mijocecr.IscsiUtil
  Name:
    C: iSCSI Util
  Summary:
    C: A simple and modern GUI for managing iSCSI
  Description:
    C: >-
      <p>iSCSI Util is a graphical application to discover, connect and manage
            iSCSI targets and sessions on Linux, including CHAP authentication,
            LUN initialization and persistence across reboots, without editing
            open-iscsi configuration files by hand.</p>
  ProjectLicense: MIT
  Categories:
  - Utility
  Url:
    homepage: https://github.com/mijocecr/iscsi-util
    bugtracker: https://github.com/mijocecr/iscsi-util/issues
  Launchable:
    desktop-id:
    - io.github.mijocecr.IscsiUtil.desktop
  Provides:
    binaries:
    - ISCSI-Util
  Releases:
  - version: 5.2.3
    unix-timestamp: 1796774400
  - version: 5.2.2
    unix-timestamp: 1796688000
  - version: 5.2.1
    unix-timestamp: 1795219200
  - version: 5.2.0
    unix-timestamp: 1795046400
  - version: 5.1.0
    unix-timestamp: 1794960000
  - version: 5.0.1
    unix-timestamp: 1794700800
  ContentRating:
    oars-1.1: {}
---
