---
layout: app

permalink: /FTPeach/
description: "FTP, FTPS, SFTP and WebDAV file transfer client"
license: "Apache-2.0"

icons:
  - FTPeach/icons/128x128/FTPeach.png
screenshots:
- https://ftpeach.com/ftpeach-dark.png

authors:
  - name: "Smooveemaan"
    url: "https://github.com/Smooveemaan"

links:
  - type: GitHub
    url: Smooveemaan/FTPeach
  - type: Download
    url: https://github.com/Smooveemaan/FTPeach/releases

desktop:
  Desktop Entry:
    Type: Application
    Name: FTPeach
    Comment: FTP, FTPS, SFTP and WebDAV file transfer client
    Exec: FTPeach
    Icon: FTPeach
    Terminal: false
    Categories: Utility
    StartupWMClass: FTPeach
    StartupNotify: false
    X-GNOME-UsesNotifications: true
    X-AppImage-Version: 0.8.2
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
    X-AppImage-Payload-License: Apache-2.0

appdata:
  Type: desktop-application
  ID: com.smooveemaan.ftpeach
  Name:
    C: FTPeach
  Summary:
    C: FTP, FTPS, SFTP and WebDAV file transfer client
  Description:
    C: >-
      <p>FTPeach is a lightweight desktop file transfer client supporting FTP, FTPS, SFTP, and WebDAV across Windows, macOS,
      and Linux.</p>
  DeveloperName:
    C: Leonid Lozovskii
  ProjectLicense: Apache-2.0
  Url:
    homepage: https://ftpeach.com
    bugtracker: https://github.com/Smooveemaan/FTPeach/issues
  Launchable:
    desktop-id:
    - FTPeach.desktop
  Screenshots:
  - default: true
    caption:
      C: Local and remote file panes, connection tabs and the transfer queue
    thumbnails: []
    source-image:
      url: https://ftpeach.com/ftpeach-dark.png
      lang: C
  ContentRating:
    oars-1.1: {}
---
