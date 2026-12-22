---
layout: app

permalink: /maratone/
description: "Music player for NetEase Cloud Music, QQ Music and your own files"

icons:
  - maratone/icons/1024x1024/maratone.png
screenshots:
- https://raw.githubusercontent.com/yasneg616/maratone/main/design/deck.jpg

authors:
  - name: "yasneg616"
    url: "https://github.com/yasneg616"

links:
  - type: GitHub
    url: yasneg616/maratone
  - type: Download
    url: https://github.com/yasneg616/maratone/releases

desktop:
  Desktop Entry:
    Name: MARATONE
    Exec: AppRun --no-sandbox %U
    Terminal: false
    Type: Application
    Icon: maratone
    StartupWMClass: MARATONE
    X-AppImage-Version: 0.7.0
    Categories: AudioVideo
  AppImageHub:
    X-AppImage-UpdateInformation: gh-releases-zsync|yasneg616|maratone|latest|MARATONE-x86_64.AppImage.zsync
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

appdata:
  Type: desktop-application
  ID: io.github.yasneg616.maratone
  Name:
    C: MARATONE
  Summary:
    C: Music player for NetEase Cloud Music, QQ Music and your own files
    ko: NetEase, QQ Music, 내 파일을 재생하는 음악 플레이어
    zh_CN: 播放网易云音乐、QQ 音乐和本机歌曲的音乐播放器
    ja: NetEase、QQ Music、手元のファイルに対応する音楽プレーヤー
    zh_TW: 播放網易雲音樂、QQ 音樂和本機歌曲的音樂播放器
  Description:
    C: >-
      <p>MARATONE is an independent music player. It plays songs from NetEase Cloud Music and QQ Music, and the music folders
      on this computer. Each service keeps its own recommendations, history and playback position.</p>
  
      <p>The Linux version is still being tested and is not stable.</p>
    ko: >-
      <p>MARATONE은 독립 음악 플레이어입니다. NetEase Cloud Music, QQ Music, 이 컴퓨터의 폴더에 있는 곡을 재생합니다. 추천, 최근 재생, 재생 위치는 서비스마다 따로 저장됩니다.</p>
  
      <p>Linux 버전은 아직 테스트 중이며 안정적이지 않습니다.</p>
    zh_CN: >-
      <p>MARATONE 是一款独立音乐播放器，可以播放网易云音乐、QQ 音乐和本机文件夹里的歌曲。每个音乐服务单独保留推荐、最近播放和续播位置。</p>
  
      <p>Linux 版仍在测试，尚不稳定。</p>
    ja: >-
      <p>MARATONE は独立した音楽プレーヤーです。NetEase Cloud Music、QQ Music、このコンピューターのフォルダーにある曲を再生できます。おすすめ、履歴、再生位置はサービスごとに保存されます。</p>
  
      <p>Linux 版はテスト中で、まだ安定していません。</p>
    zh_TW: >-
      <p>MARATONE 是一款獨立音樂播放器，可以播放網易雲音樂、QQ 音樂和本機資料夾裡的歌曲。每個音樂服務各自保留推薦、最近播放和續播位置。</p>
  
      <p>Linux 版仍在測試，尚不穩定。</p>
  Url:
    homepage: https://github.com/yasneg616/maratone
    bugtracker: https://github.com/yasneg616/maratone/issues
  Launchable:
    desktop-id:
    - io.github.yasneg616.maratone.desktop
  Screenshots:
  - default: true
    caption:
      C: The deck, playing a built-in track
    thumbnails: []
    source-image:
      url: https://raw.githubusercontent.com/yasneg616/maratone/main/design/deck.jpg
      lang: C
  - caption:
      C: Orbit view
    thumbnails: []
    source-image:
      url: https://raw.githubusercontent.com/yasneg616/maratone/main/design/ring.jpg
      lang: C
  - caption:
      C: Immersive mode
    thumbnails: []
    source-image:
      url: https://raw.githubusercontent.com/yasneg616/maratone/main/design/immersive.jpg
      lang: C
  Releases:
  - version: 0.7.0
    unix-timestamp: 1797897600
---
