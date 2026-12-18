---
layout: app

permalink: /Dript/
description: "Save rare music as local files"
license: "MIT"

icons:
  - Dript/icons/632x632/dript.png

screenshots:
  - Dript/screenshot.png

authors:
  - name: "DOCKPORT"
    url: "https://github.com/DOCKPORT"

links:
  - type: GitHub
    url: DOCKPORT/dript
  - type: Download
    url: https://github.com/DOCKPORT/dript/releases

desktop:
  Desktop Entry:
    Name: DRIPT
    Comment: Save rare music as local files
    Exec: dript
    Icon: dript
    Type: Application
    Categories: AudioVideo
    Terminal: false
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
    X-AppImage-Glibc-Required: GLIBC_2.35
    X-AppImage-Payload-License: MIT

appdata:
  Type: desktop-application
  ID: com.dockport.Dript
  Name:
    C: DRIPT
  Summary:
    C: Save rare music as local files
  Description:
    C: >-
      <p>DRIP&apos;T downloads audio from a link and saves one local file. Paste a link from YouTube, SoundCloud, or any site
      that yt-dlp supports, pick MP3, WAV, or FLAC, and choose a folder.</p>
  
      <p>The AppImage bundles yt-dlp and FFmpeg, so the user installs nothing. Files carry the track title as the name and as
      the title tag, and MP3 and FLAC files include cover art.</p>
  ProjectLicense: MIT
  Categories:
  - AudioVideo
  - Audio
  Url:
    homepage: https://github.com/DOCKPORT/dript
    bugtracker: https://github.com/DOCKPORT/dript/issues
  Launchable:
    desktop-id:
    - dript.desktop
  Releases:
  - version: 1.0.0
    unix-timestamp: 1796083200
---
