---
layout: app

permalink: /JPEG_Viewer/
description: "Fast and lightweight GPU-accelerated image viewer"
license: "GPL-3.0"

icons:
  - JPEG_Viewer/icons/512x512/com.jpegviewer.JpegViewer.png

screenshots:
  - JPEG_Viewer/screenshot.png

authors:
  - name: "MobinWeekend"
    url: "https://github.com/MobinWeekend"

links:
  - type: GitHub
    url: MobinWeekend/Jpeg-Viewer
  - type: Download
    url: https://github.com/MobinWeekend/Jpeg-Viewer/releases

desktop:
  Desktop Entry:
    Name: JPEG Viewer
    GenericName: Image Viewer
    Comment: Fast and lightweight GPU-accelerated image viewer
    Exec: jpeg_viewer %F
    Icon: com.jpegviewer.JpegViewer
    Terminal: false
    Type: Application
    Categories: Graphics
    MimeType: application/x-jpeg-viewer-queue
    Keywords: image
    StartupNotify: true
    StartupWMClass: com.jpegviewer.JpegViewer
  AppImageHub:
    X-AppImage-UpdateInformation: gh-releases-zsync|MobinWeekend|Jpeg-Viewer|latest|JPEG-Viewer-*-x86_64.AppImage.zsync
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
---
