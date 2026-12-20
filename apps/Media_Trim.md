---
layout: app

permalink: /Media_Trim/
description: "Trim video, export WebM or system-encoded MP4, and extract audio"

icons:
  - Media_Trim/icons/256x256/sc-media-trim.png

screenshots:
  - Media_Trim/screenshot.png

authors:
  - name: "sc-software-tools"
    url: "https://github.com/sc-software-tools"

links:
  - type: GitHub
    url: sc-software-tools/sc-utility-suite-dist
  - type: Download
    url: https://github.com/sc-software-tools/sc-utility-suite-dist/releases

desktop:
  Desktop Entry:
    Type: Application
    Name: Media Trim
    GenericName: Media Trimmer
    Comment: Trim video, export WebM or system-encoded MP4, and extract audio
    Exec: sc-media-trim %F
    Icon: sc-media-trim
    Terminal: false
    Categories: AudioVideo
    StartupWMClass: MediaTrim.Desktop
    MimeType: video/mp4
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
    X-AppImage-Glibc-Required: GLIBC_2.33
---
