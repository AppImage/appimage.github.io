---
layout: app

permalink: /Porta/
description: "Browse files on servers, object storage and cloud drives"
license: "GPL-3.0-only"

icons:
  - Porta/icons/scalable/com.meserico.porta.svg
screenshots:
- https://raw.githubusercontent.com/meserico/porta/main/assets/screenshots/main.png

authors:
  - name: "meserico"
    url: "https://github.com/meserico"

links:
  - type: GitHub
    url: meserico/porta
  - type: Download
    url: https://github.com/meserico/porta/releases

desktop:
  Desktop Entry:
    Type: Application
    Name: Porta
    GenericName: Network File Browser
    Comment: Browse FTP, SFTP, WebDAV, SMB, object storage and cloud drives
    Exec: porta
    Icon: com.meserico.porta
    Terminal: false
    Categories: Network
    Keywords: ftp
    StartupWMClass: com.meserico.porta
  AppImageHub:
    X-AppImage-UpdateInformation: gh-releases-zsync|meserico|porta|latest|Porta-*-linux-x86_64.AppImage.zsync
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
  ID: com.meserico.porta
  Name:
    C: Porta
  Summary:
    C: Browse files on servers, object storage and cloud drives
  Description:
    C: >-
      <p>Porta is a modern network file browser supporting FTP, FTPS, SFTP, WebDAV, SMB, Amazon S3,
          Google Cloud Storage, Azure Blob, Google Drive, OneDrive, Dropbox, Nextcloud and ownCloud,
          with optional client-side AES-256-GCM encryption.</p>
  ProjectLicense: GPL-3.0-only
  Url:
    homepage: https://meserico.github.io/porta/
    bugtracker: https://github.com/meserico/porta/issues
  Launchable:
    desktop-id:
    - com.meserico.porta.desktop
  Screenshots:
  - default: true
    thumbnails: []
    source-image:
      url: https://raw.githubusercontent.com/meserico/porta/main/assets/screenshots/main.png
      lang: C
  Releases:
  - version: 2.0.3
    unix-timestamp: 1798070400
  ContentRating:
    oars-1.1: {}
---
