---
layout: app

permalink: /Skali/
description: "Sovereign self-hosted video publisher for Cloudflare"
license: "MIT"

icons:
  - Skali/icons/256x256/skali.png
screenshots:
- https://raw.githubusercontent.com/toorop/skali/main/assets/screenshots/desktop-queue.jpg

authors:
  - name: "toorop"
    url: "https://github.com/toorop"

links:
  - type: GitHub
    url: toorop/skali
  - type: Download
    url: https://github.com/toorop/skali/releases

desktop:
  Desktop Entry:
    Name: Skali
    GenericName: Video Publisher
    Comment: Sovereign self-hosted video publisher for Cloudflare
    Exec: skali-desktop %F
    Icon: skali
    Terminal: false
    Type: Application
    Categories: AudioVideo
    MimeType: video/mp4
    StartupNotify: true
    StartupWMClass: skali-desktop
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
    X-AppImage-Payload-License: MIT

appdata:
  Type: desktop-application
  ID: com.dppst.skali
  Name:
    C: Skali
  Summary:
    C: Sovereign self-hosted video publisher for Cloudflare
  Description:
    C: >-
      <p>Skali is an open-source, self-hosted video platform running on your own
            Cloudflare account (Workers, D1, and private R2) with zero egress fees,
            zero trackers, and zero cookie banners.</p>
      <p>The Skali desktop application encodes videos locally into adaptive HLS
            using hardware or CPU FFmpeg acceleration, imports channels from YouTube,
            uploads directly to your private R2 bucket, and handles 1-click deployment,
            updates, and rollback of your Cloudflare instance.</p>
  ProjectLicense: MIT
  Categories:
  - AudioVideo
  - Video
  Url:
    homepage: https://skali.dppst.com
    bugtracker: https://github.com/toorop/skali/issues
  Launchable:
    desktop-id:
    - skali.desktop
  Provides:
    binaries:
    - skali-desktop
    - skali
  Screenshots:
  - default: true
    caption:
      C: Local HLS encoding and direct Cloudflare R2 publishing queue
    thumbnails: []
    source-image:
      url: https://raw.githubusercontent.com/toorop/skali/main/assets/screenshots/desktop-queue.jpg
      lang: C
  - caption:
      C: 1-click Cloudflare Workers, D1, and R2 instance deployment
    thumbnails: []
    source-image:
      url: https://raw.githubusercontent.com/toorop/skali/main/assets/screenshots/desktop-deploy.jpg
      lang: C
  ContentRating:
    oars-1.1: {}
---
