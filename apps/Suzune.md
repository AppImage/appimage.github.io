---
layout: app

permalink: /Suzune/
description: "Simple parametric EQ for your audio output"
license: "GPL-3.0-or-later AND Apache-2.0 AND OFL-1.1"

icons:
  - Suzune/icons/scalable/suzune.svg
screenshots:
- https://raw.githubusercontent.com/Anifyuli/suzune/main/data/screenshots/equalizer.png

authors:
  - name: "Anifyuli"
    url: "https://github.com/Anifyuli"

links:
  - type: GitHub
    url: Anifyuli/suzune
  - type: Download
    url: https://github.com/Anifyuli/suzune/releases

desktop:
  Desktop Entry:
    Type: Application
    Name: Suzune Simpletune
    GenericName: Equalizer
    GenericName[id]: Equalizer
    GenericName[ja]: イコライザー
    GenericName[zh_CN]: 均衡器
    GenericName[zh_TW]: 等化器
    GenericName[zh_HK]: 等化器
    Comment: Simple parametric EQ for your audio output
    Comment[id]: EQ parametrik sederhana untuk output audiomu
    Comment[ja]: 音声出力のためのシンプルなパラメトリック EQ
    Comment[zh_CN]: 简洁的音频输出参数均衡器
    Comment[zh_TW]: 簡潔的音訊輸出參數等化器
    Comment[zh_HK]: 簡潔的音訊輸出參數等化器
    Exec: suzune
    Icon: suzune
    Terminal: false
    Categories: AudioVideo
    Keywords: equalizer
    Keywords[id]: equalizer
    Keywords[ja]: イコライザー
    Keywords[zh_CN]: 均衡器
    Keywords[zh_TW]: 等化器
    Keywords[zh_HK]: 等化器
    StartupWMClass: suzune
    X-AppImage-Version: 0.6.0
  AppImageHub:
    X-AppImage-UpdateInformation: gh-releases-zsync|Anifyuli|suzune|latest|Suzune_Simpletune-*-x86_64.AppImage.zsync
    X-AppImage-Signature: 'directory ''/home/runner/.gnupg'' created keybox ''/home/runner/.gnupg/pubring.kbx''
      created [don''t know]: invalid packet (ctb=0a) no signature found the signature
      could not be verified. Please remember that the signature file (.sig or .asc)
      should be the first file given on the command line.'
    X-AppImage-Type: 2
    X-AppImage-Architecture: x86_64
    X-AppImage-Libc: host
    X-AppImage-Runtime: static
    X-AppImage-Self-Contained: false
    X-AppImage-Glibc-Required: GLIBC_2.34
    X-AppImage-Payload-License: GPL-3.0
---
