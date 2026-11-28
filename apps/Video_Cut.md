---
layout: app

permalink: /Video_Cut/
description: "Easy-to-use tool to cut and merge videos, add images, crop, and rotate"
license: "GPL-3.0-or-later"

icons:
  - Video_Cut/icons/scalable/io.github.thor27.video-cut.svg
screenshots:
- https://raw.githubusercontent.com/thor27/video-cut/v0.2.0/screenshot.png

authors:
  - name: "thor27"
    url: "https://github.com/thor27"

links:
  - type: GitHub
    url: thor27/video-cut
  - type: Download
    url: https://github.com/thor27/video-cut/releases

desktop:
  Desktop Entry:
    Name: Video Cut
    Comment: Easy-to-use tool to cut and merge videos, add images, crop, and rotate
    Exec: video-cut %F
    TryExec: video-cut
    Icon: io.github.thor27.video-cut
    Terminal: false
    Type: Application
    Categories: AudioVideo
    MimeType: video/mp4
    StartupNotify: true
    StartupWMClass: io.github.thor27.video-cut
    Keywords: video
    X-AppImage-Version: 0.7.0
  AppImageHub:
    X-AppImage-Signature: 'directory ''/home/runner/.gnupg'' created keybox ''/home/runner/.gnupg/pubring.kbx''
      created [don''t know]: invalid packet (ctb=0a) no signature found the signature
      could not be verified. Please remember that the signature file (.sig or .asc)
      should be the first file given on the command line.'
    X-AppImage-Type: 2
    X-AppImage-Architecture: x86_64
    X-AppImage-Libc: bundled
    X-AppImage-Runtime: static
    X-AppImage-Self-Contained: true
    X-AppImage-Payload-License: GPL-3.0
---
