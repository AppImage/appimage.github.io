---
layout: app

permalink: /USB_Flasher/
description: "Write bootable ISO & raw DD images to USB"

icons:
  - USB_Flasher/icons/256x256/sc-usb-flasher.png

screenshots:
  - USB_Flasher/screenshot.png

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
    Name: USB Flasher
    GenericName: USB Image Writer
    Comment: Write bootable ISO & raw DD images to USB
    Exec: sc-usb-flasher %F
    Icon: sc-usb-flasher
    Terminal: false
    Categories: System
    StartupWMClass: UsbFlasher.Desktop
    MimeType: application/x-iso9660-image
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
