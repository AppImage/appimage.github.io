---
layout: app

permalink: /Lekis_Music/
description: "Hi-Fi music player for local libraries and media servers"
license: "MPL-2.0"

icons:
  - Lekis_Music/icons/256x256/lekis.png

screenshots:
  - Lekis_Music/screenshot.png

authors:
  - name: "aoxzh"
    url: "https://github.com/aoxzh"

links:
  - type: GitHub
    url: aoxzh/lekis-music
  - type: Download
    url: https://github.com/aoxzh/lekis-music/releases

desktop:
  Desktop Entry:
    Name: Lekis Music
    Name[zh_CN]: 月兔音乐
    Name[zh_TW]: 月兔音乐
    Name[zh_HK]: 月兔音乐
    GenericName: Music Player
    GenericName[zh_CN]: 音乐播放器
    Comment: Hi-Fi music player for local libraries and media servers
    Comment[zh_CN]: 本地与媒体服务器高解析音乐播放器
    Keywords: music
    Exec: lekis %U
    Icon: lekis
    Type: Application
    Categories: AudioVideo
    StartupWMClass: dev.lekis.lekis
    Terminal: false
    X-AppImage-Version: 0.8.12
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
    X-AppImage-Payload-License: MPL-2.0

appdata:
  Type: desktop-application
  ID: dev.lekis.lekis
  Name:
    C: Lekis Music
    zh-CN: 月兔音乐
  Summary:
    C: Hi-Fi music player for local libraries and media servers
    zh-CN: 本地与媒体服务器高解析音乐播放器
  Description:
    C: >-
      <p>Lekis Music is a cross-platform music player with a Rust audio core for local libraries, SMB/WebDAV/SFTP/NFS shares,
      and OpenSubsonic/Jellyfin/Emby/Plex media servers.</p>
  DeveloperName:
    C: aoxzh
  ProjectLicense: MPL-2.0
  Url:
    homepage: https://github.com/aoxzh/lekis-music
  Launchable:
    desktop-id:
    - dev.lekis.lekis.desktop
  Provides:
    binaries:
    - lekis
  Releases:
  - version: 0.8.12
    unix-timestamp: 1796342400
  ContentRating:
    oars-1.1: {}
---
