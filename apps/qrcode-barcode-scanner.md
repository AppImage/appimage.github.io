---
layout: app

permalink: /qrcode-barcode-scanner/
description: "Read QR codes and barcodes from image files"
license: "MIT AND Apache-2.0"

icons:
  - qrcode-barcode-scanner/icons/256x256/qrcode-barcode-scanner.png
screenshots:
- https://raw.githubusercontent.com/qrcode-ai-com/qrcode-barcode-scanner-rust/main/distribution/appimage/screenshot.png

authors:
  - name: "qrcode-ai-com"
    url: "https://github.com/qrcode-ai-com"

links:
  - type: GitHub
    url: qrcode-ai-com/qrcode-barcode-scanner-rust
  - type: Download
    url: https://github.com/qrcode-ai-com/qrcode-barcode-scanner-rust/releases

desktop:
  Desktop Entry:
    Type: Application
    Name: qrcode-barcode-scanner
    GenericName: QR Code and Barcode Scanner
    Comment: Read QR codes and barcodes from image files, on this computer
    Exec: qrscan
    Icon: qrcode-barcode-scanner
    Terminal: true
    Categories: Utility
    Keywords: qr
    X-AppImage-Version: 0.14.0
  AppImageHub:
    X-AppImage-UpdateInformation: gh-releases-zsync|qrcode-ai-com|qrcode-barcode-scanner-rust|appimage-latest|qrcode-barcode-scanner-*-x86_64.AppImage.zsync
    X-AppImage-Signature: 'directory ''/home/runner/.gnupg'' created keybox ''/home/runner/.gnupg/pubring.kbx''
      created [don''t know]: invalid packet (ctb=0a) no signature found the signature
      could not be verified. Please remember that the signature file (.sig or .asc)
      should be the first file given on the command line.'
    X-AppImage-Type: 2
    X-AppImage-Architecture: x86_64
    X-AppImage-Libc: none
    X-AppImage-Runtime: static
    X-AppImage-Self-Contained: true
    X-AppImage-Payload-License: MIT

appdata:
  Type: console-application
  ID: com.qrcode_ai.qrcode_barcode_scanner
  Name:
    C: QR Code & Barcode Scanner
  Summary:
    C: Read QR codes and barcodes from image files
  Description:
    C: >-
      <p>qrscan reads the QR codes, barcodes and other 2D codes of an image file and prints what it
            found as JSON: the format of each code, its exact content and where it sits in the image.</p>
      <p>Download the x86_64 file for a PC or the aarch64 file for an ARM machine, make it
            executable, then give it an image: ./qrcode-barcode-scanner-0.14.0-x86_64.AppImage label.png</p>
      <p>One label that holds a QR code and a Code 128 barcode gives both in the same report. The
            program also reads Data Matrix, Aztec, PDF417, EAN, UPC and the other common formats.</p>
      <p>For a QR code it also gives a scannability score, with the reasons behind it. That helps
            before printing an artistic or AI-generated QR code.</p>
      <p>The program is static: it runs on glibc and musl systems, from Debian to Alpine Linux.</p>
  
      <p>It runs on this computer. No image and no result is sent over the network, and a decoded
            link is never opened.</p>
  DeveloperName:
    C: QR Code AI
  ProjectLicense: MIT AND Apache-2.0
  Url:
    homepage: https://qrcode-ai.com/en-US/qr-code-scanner/cli
    bugtracker: https://github.com/qrcode-ai-com/qrcode-barcode-scanner-rust/issues
    help: https://qrcode-ai.com/en-US/barcode-scanner/cli
  Launchable:
    desktop-id:
    - qrcode-barcode-scanner.desktop
  Provides:
    binaries:
    - qrscan
  Screenshots:
  - default: true
    caption:
      C: One scan returns the QR code and the Code 128 barcode of a label
    thumbnails: []
    source-image:
      url: https://raw.githubusercontent.com/qrcode-ai-com/qrcode-barcode-scanner-rust/main/distribution/appimage/screenshot.png
      width: 1920
      height: 1080
      lang: C
  Releases:
  - version: 0.14.0
    unix-timestamp: 1797206400
  ContentRating:
    oars-1.1: {}
---
