---
layout: app

permalink: /iBestOffice-releases/
description: "iBest Office — bộ văn phòng miễn phí: iDoc (văn bản như Word), iSheet (bảng tính như Excel), iSlide (trình chiếu như PowerPoint), iPDF; mở và lưu thẳng tệp Word, Excel, PowerPoint; AI giọng nói chạy ngay trên máy."

icons:
  - iBestOffice-releases/icons/512x512/ibestoffice.png

screenshots:
  - iBestOffice-releases/screenshot.png

authors:
  - name: "dienmoc86"
    url: "https://github.com/dienmoc86"

links:
  - type: GitHub
    url: dienmoc86/iBestOffice-releases
  - type: Download
    url: https://github.com/dienmoc86/iBestOffice-releases/releases

desktop:
  Desktop Entry:
    Name: iBest Office
    Exec: AppRun %U
    Terminal: false
    Type: Application
    Icon: ibestoffice
    StartupWMClass: ibestoffice
    X-AppImage-Version: 1.8.9
    GenericName: Bộ văn phòng
    Comment: 'iBest Office — bộ văn phòng miễn phí: iDoc (văn bản như Word), iSheet
      (bảng tính như Excel), iSlide (trình chiếu như PowerPoint), iPDF'
    Keywords: office
    MimeType: application/vnd.openxmlformats-officedocument.wordprocessingml.document
    Categories: Office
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
    X-AppImage-Glibc-Required: GLIBC_2.25

electron: {"name":"ioffice","private":true,"version":"1.8.9","description":"iBest Office - bộ ứng dụng văn phòng miễn phí: iDoc (văn bản), iSheet (bảng tính), iSlide (trình chiếu); mở và lưu tệp Word, Excel, PowerPoint","author":"iBest Office","homepage":"https://ibestgroup.vn","desktopName":"ibestoffice.desktop","type":"module","main":"desktop/main.cjs","dependencies":{"bytenode":"^2.1.0","mathlive":"^0.111.4"}}
---
