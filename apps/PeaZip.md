---
layout: app

permalink: /PeaZip/
description: "PeaZip archive manager"
license: "MIT"

icons:
  - PeaZip/icons/scalable/peazip.svg

screenshots:
  - PeaZip/screenshot.png

authors:
  - name: "ferion11"
    url: "https://github.com/ferion11"

links:
  - type: GitHub
    url: ferion11/PeaZip_Appimage
  - type: Download
    url: https://github.com/ferion11/PeaZip_Appimage/releases

desktop:
  Desktop Entry:
    StartupWMClass: peazip
    Name: PeaZip
    Comment: PeaZip archive manager
    Exec: peazip %F
    TryExec: peazip
    Icon: peazip
    Type: Application
    Terminal: false
    Categories: Utility
    Keywords: zip
    MimeType: application/bzip2
    Actions: add
    X-AppImage-Name: PeaZip
    X-AppImage-Version: 11.5.0-1
    X-AppImage-Arch: x86_64
  Desktop Action add:
    Name: PeaZip, add to archive
    Exec: peazip -add2archive %F
    Icon: peazip_add
  Desktop Action extract:
    Name: PeaZip, extract archive(s)
    Exec: peazip -ext2main %F
    Icon: peazip_extract
  Desktop Action extracthere:
    Name: PeaZip, extract here
    Exec: peazip -ext2here %F
    Icon: peazip_extract
  Desktop Action extractheresmart:
    Name: PeaZip, extract here (smart new folder)
    Exec: peazip -ext2folder %F
    Icon: peazip_extract
  AppImageHub:
    X-AppImage-UpdateInformation: gh-releases-zsync|ferion11|PeaZip_Appimage|last-master|*x86_64.AppImage.zsync
    X-AppImage-Signature: 'directory ''/home/runner/.gnupg'' created keybox ''/home/runner/.gnupg/pubring.kbx''
      created [don''t know]: invalid packet (ctb=0a) no signature found the signature
      could not be verified. Please remember that the signature file (.sig or .asc)
      should be the first file given on the command line.'
    X-AppImage-Type: 2
    X-AppImage-Architecture: x86_64
    X-AppImage-Libc: bundled
    X-AppImage-Runtime: static
    X-AppImage-Self-Contained: true
    X-AppImage-Payload-License: MIT
---
