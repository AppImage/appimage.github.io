---
layout: app

permalink: /5DO/
description: "Play 3DO Interactive Multiplayer discs and images"
license: "LicenseRef-FreeDO-modified-LGPL-2.1"

icons:
  - 5DO/icons/scalable/5do.svg
screenshots:
- https://purelogiccode.github.io/5DO/assets/screenshots/star-control-ii.png

authors:
  - name: "purelogiccode"
    url: "https://github.com/purelogiccode"

links:
  - type: GitHub
    url: purelogiccode/5DO
  - type: Download
    url: https://github.com/purelogiccode/5DO/releases

desktop:
  Desktop Entry:
    Type: Application
    Name: 5DO
    GenericName: 3DO Emulator
    GenericName[de]: 3DO-Emulator
    GenericName[es]: Emulador de 3DO
    GenericName[fr]: Émulateur 3DO
    GenericName[it]: Emulatore 3DO
    GenericName[ja]: 3DOエミュレーター
    GenericName[ko]: 3DO 에뮬레이터
    GenericName[pt_BR]: Emulador de 3DO
    GenericName[zh_CN]: 3DO 模拟器
    Comment: Play 3DO Interactive Multiplayer discs and images
    Comment[de]: 3DO-Interactive-Multiplayer-Discs und -Images abspielen
    Comment[es]: Reproducir discos e imágenes de 3DO Interactive Multiplayer
    Comment[fr]: Lire des disques et images 3DO Interactive Multiplayer
    Comment[it]: Avvia dischi e immagini 3DO Interactive Multiplayer
    Comment[ja]: 3DO インタラクティブ マルチプレイヤーのディスクとイメージを再生
    Comment[ko]: 3DO 인터랙티브 멀티플레이어 디스크와 이미지 실행
    Comment[pt_BR]: Jogar discos e imagens do 3DO Interactive Multiplayer
    Comment[zh_CN]: 运行 3DO Interactive Multiplayer 光盘与镜像
    Exec: 5do %f
    TryExec: 5do
    Icon: 5do
    Terminal: false
    Categories: Game
    Keywords: 3DO
    StartupNotify: true
    StartupWMClass: FiveDo
    SingleMainWindow: true
    Actions: Fullscreen
    MimeType: application/x-3do-disc
    X-AppImage-Version: 1.23.0
  Desktop Action Fullscreen:
    Name: Play in fullscreen
    Name[de]: Im Vollbild abspielen
    Name[es]: Reproducir en pantalla completa
    Name[fr]: Lire en plein écran
    Name[it]: Riproduci a schermo intero
    Name[ja]: 全画面でプレイ
    Name[ko]: 전체 화면으로 실행
    Name[pt_BR]: Jogar em tela cheia
    Name[zh_CN]: 全屏播放
    Exec: 5do --fullscreen %f
  AppImageHub:
    X-AppImage-UpdateInformation: gh-releases-zsync|purelogiccode|5DO|latest|5do-*-linux-x86_64.AppImage.zsync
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
---
