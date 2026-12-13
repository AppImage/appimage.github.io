---
layout: app

permalink: /rpm/
description: "A music player for your own music"
license: "MPL-2.0"

icons:
  - rpm/icons/512x512/com.rpmrpmrpm.rpm.png
screenshots:
- https://raw.githubusercontent.com/rpmrpmrpm/rpm-desktop/main/docs/screenshots/playing.jpg

authors:

links:
  - type: Download
    url: https://rpmrpmrpm.com/get/rpm-x86_64.AppImage

desktop:
  Desktop Entry:
    Type: Application
    Name: rpm
    GenericName: Music Player
    GenericName[fr]: Lecteur de musique
    GenericName[es]: Reproductor de música
    GenericName[de]: Musikplayer
    GenericName[zh_CN]: 音乐播放器
    Comment: A music player for your own music
    Comment[fr]: Un lecteur pour votre propre musique
    Comment[es]: Un reproductor para tu propia música
    Comment[de]: Ein Musikplayer für Ihre eigene Musik
    Comment[zh_CN]: 为你自己的音乐打造的音乐播放器
    Keywords: music
    Keywords[fr]: musique
    Keywords[es]: música
    Keywords[de]: Musik
    Keywords[zh_CN]: 音乐
    Exec: rpm
    Icon: com.rpmrpmrpm.rpm
    Terminal: false
    Categories: AudioVideo
    StartupNotify: true
    StartupWMClass: rpm
    X-AppImage-Version: 1.1.1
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
    X-AppImage-Glibc-Required: GLIBC_2.34

appdata:
  Type: desktop-application
  ID: com.rpmrpmrpm.rpm
  Name:
    C: rpm
  Summary:
    fr: Un lecteur pour votre propre musique
    C: A music player for your own music
    es: Un reproductor para tu propia música
    zh_CN: 为你自己的音乐打造的音乐播放器
    de: Ein Musikplayer für Ihre eigene Musik
  Description:
    fr: >-
      <p>rpm lit la musique qui vous appartient : les fichiers de cet ordinateur, d&apos;un autre de vos ordinateurs ou d&apos;un
      NAS, et votre bibliothèque rpm dans le cloud. Il présente votre collection comme des disques sur un mur d&apos;albums,
      trouve les informations, les pochettes et les paroles de vos albums, et garde votre bibliothèque à jour avec les apps
      rpm de votre téléphone et de votre téléviseur.</p>
    C: >-
      <p>rpm plays the music you own: the files on this computer, on another of your computers or a NAS, and your rpm cloud
      library. It shows your collection as records on an album wall, finds the details, artwork and lyrics of your albums, and
      keeps your library in step with the rpm apps on your phone and TV.</p>
    es: >-
      <p>rpm reproduce la música que es tuya: los archivos de este ordenador, de otro de tus ordenadores o de un NAS, y tu biblioteca
      de rpm en la nube. Muestra tu colección como discos en un muro de álbumes, encuentra los datos, las portadas y las letras
      de tus álbumes, y mantiene tu biblioteca al día con las apps de rpm de tu teléfono y tu televisor.</p>
    zh_CN: >-
      <p>rpm 播放属于你的音乐：这台电脑上的文件、你其他电脑或 NAS 上的文件，以及你的 rpm 云音乐库。它把你的收藏以唱片的形式展示在专辑墙上，为你的专辑查找信息、封面和歌词，并让你的音乐库与手机和电视上的 rpm 应用保持同步。</p>
    de: >-
      <p>rpm spielt die Musik, die Ihnen gehört: die Dateien auf diesem Computer, auf einem anderen Ihrer Computer oder einem
      NAS, und Ihre rpm-Bibliothek in der Cloud. Es zeigt Ihre Sammlung als Platten auf einer Albumwand, findet die Angaben,
      Cover und Songtexte Ihrer Alben und hält Ihre Bibliothek mit den rpm-Apps auf Ihrem Telefon und Fernseher abgeglichen.</p>
  ProjectLicense: MPL-2.0
  Url:
    homepage: https://rpmrpmrpm.com
    bugtracker: https://github.com/rpmrpmrpm/rpm-desktop/issues
  Launchable:
    desktop-id:
    - com.rpmrpmrpm.rpm.desktop
  Screenshots:
  - default: true
    thumbnails: []
    source-image:
      url: https://raw.githubusercontent.com/rpmrpmrpm/rpm-desktop/main/docs/screenshots/playing.jpg
      lang: C
  - thumbnails: []
    source-image:
      url: https://raw.githubusercontent.com/rpmrpmrpm/rpm-desktop/main/docs/screenshots/home.jpg
      lang: C
  - thumbnails: []
    source-image:
      url: https://raw.githubusercontent.com/rpmrpmrpm/rpm-desktop/main/docs/screenshots/album-wall.jpg
      lang: C
  - thumbnails: []
    source-image:
      url: https://raw.githubusercontent.com/rpmrpmrpm/rpm-desktop/main/docs/screenshots/pegasus.jpg
      lang: C
  Releases:
  - version: 1.1.1
    unix-timestamp: 1797033600
  ContentRating:
    oars-1.1: {}
---
