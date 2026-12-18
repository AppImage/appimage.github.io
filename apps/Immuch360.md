---
layout: app

permalink: /Immuch360/
description: "Photos and videos, 360° included, with or without an Immich server"
license: "AGPL-3.0-only"

icons:
  - Immuch360/icons/128x128/com.aprogsys.immuch360.png

screenshots:
  - Immuch360/screenshot.png

authors:
  - name: "freeKC"
    url: "https://github.com/freeKC"

links:
  - type: GitHub
    url: freeKC/Immuch360
  - type: Download
    url: https://github.com/freeKC/Immuch360/releases

desktop:
  Desktop Entry:
    Type: Application
    Name: Immuch360 Desktop
    GenericName: Photo and video viewer
    Comment: Photos and videos, 360° included, from Immich, your folders and your network
      shares
    Exec: immuch360 %F
    Icon: com.aprogsys.immuch360
    Terminal: false
    StartupNotify: true
    StartupWMClass: com.aprogsys.immuch360
    PrefersNonDefaultGPU: true
    Categories: Graphics
    Keywords: Immich
    MimeType: image/jpeg
    X-AppImage-Version: 3.4.8-desktop.38
  AppImageHub:
    X-AppImage-UpdateInformation: gh-releases-zsync|freeKC|Immuch360|appimage-update|Immuch360-Desktop-*-x86_64.AppImage.zsync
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
    X-AppImage-Payload-License: AGPL-3.0

appdata:
  Type: desktop-application
  ID: com.aprogsys.immuch360
  Name:
    C: Immuch360 Desktop
  Summary:
    C: Photos and videos, 360° included, with or without an Immich server
  Description:
    C: >-
      <p>Immuch360 Desktop is the computer version of Immuch360, a media app for 360° photos and videos and for flat
            ones: the timeline and albums of your Immich server, the folders of the computer, SMB, WebDAV and DLNA shares and
            Plex, Jellyfin and Emby servers, in one window.</p>
  ProjectLicense: AGPL-3.0-only
  Url:
    homepage: https://immuch360.com
    bugtracker: https://github.com/freeKC/Immuch360/issues
  Launchable:
    desktop-id:
    - com.aprogsys.immuch360.desktop
  Releases:
  - version: 3.4.8
    unix-timestamp: 1796083200
  ContentRating:
    oars-1.1: {}
---
