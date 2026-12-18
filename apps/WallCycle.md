---
layout: app

permalink: /WallCycle/
description: "Multi-monitor desktop wallpaper slideshow with live overlays and online galleries"
license: "Apache-2.0"

icons:
  - WallCycle/icons/512x512/wallcycle.png

screenshots:
  - WallCycle/screenshot.png

authors:
  - name: "nightranger73"
    url: "https://github.com/nightranger73"

links:
  - type: GitHub
    url: nightranger73/WallCycle
  - type: Download
    url: https://github.com/nightranger73/WallCycle/releases

desktop:
  Desktop Entry:
    Type: Application
    Version: 1.0
    Name: WallCycle
    Comment: Desktop wallpaper slideshow with real-time Date & Time overlay, luminance
      filter, and multi-monitor support
    Exec: wallcycle
    Icon: wallcycle
    Terminal: false
    Categories: Utility
    StartupNotify: false
    Actions: Next
  Desktop Action Next:
    Name: Next Wallpaper
    Exec: wallcycle --next
  Desktop Action Previous:
    Name: Previous Wallpaper
    Exec: wallcycle --previous
  Desktop Action TogglePause:
    Name: Pause / Resume Slideshow
    Exec: wallcycle --toggle-pause
  Desktop Action Favorite:
    Name: Save Current to Favorites
    Exec: wallcycle --favorite
  Desktop Action Blacklist:
    Name: Blacklist Current Wallpaper
    Exec: wallcycle --blacklist
  Desktop Action Info:
    Name: Open Info on WallHaven.cc
    Exec: wallcycle --info
  AppImageHub:
    X-AppImage-UpdateInformation: gh-releases-zsync|nightranger73|WallCycle|latest|WallCycle-*-x86_64.AppImage.zsync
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
    X-AppImage-Payload-License: CC0-1.0

appdata:
  Type: desktop-application
  ID: io.github.nightranger73.wallcycle
  Name:
    C: WallCycle
  Summary:
    C: Multi-monitor desktop wallpaper slideshow with live overlays and online galleries
  Description:
    C: >-
      <p>WallCycle is a cross-platform desktop wallpaper manager and slideshow engine featuring smooth transitions, real-time
      date, time, and tag or description overlays, luminance filtering, orientation-aware multi-monitor matching, and built-in
      online wallpaper galleries.</p>
  DeveloperName:
    C: nightranger73
  ProjectLicense: Apache-2.0
  Url:
    homepage: https://github.com/nightranger73/WallCycle
    bugtracker: https://github.com/nightranger73/WallCycle/issues
  Launchable:
    desktop-id:
    - wallcycle.desktop
  Provides:
    binaries:
    - wallcycle
  Releases:
  - version: 0.7.5
    unix-timestamp: 1796774400
  ContentRating:
    oars-1.1: {}
---
