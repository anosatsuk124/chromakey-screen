# chromakey-screen

[English](#english) | [日本語](#日本語)

---

## English

A generic solid-color background window for chroma key passthrough (e.g.
[WiVRn](https://github.com/WiVRn/WiVRn) client-side chroma key). Single Go
binary built with [Gio UI](https://gioui.org), running natively on both
Wayland and X11 (Wayland is tried first, with X11 fallback at runtime).

Show it behind your desktop windows inside VR, set your headset's chroma key
to the same color, and everything painted in that color becomes passthrough.

### Features

- Fullscreen solid-color fill that follows window resizes
- HSV sliders, hex input (`#RRGGBB`) and one-click presets — slider-based
  controls stay easy to operate with a VR laser pointer
- Current-color swatch bar
- Click the background to open the panel; hide it with the **Hide** button
  or <kbd>Tab</kbd> so only the pure key color remains; <kbd>Esc</kbd> quits
- The last used color is persisted to `~/.config/chromakey-screen/color`

### Install

Requires Go and the usual Linux GUI shared libraries (libwayland, libX11,
libxkbcommon, libEGL).

```sh
./install.sh                 # installs to ~/.local (binary + .desktop entry)
PREFIX=/usr/local ./install.sh
```

The desktop entry ("Chroma Key Screen") makes it launchable from XDG
launchers such as the WayVR dashboard's Applications tab.

### Usage

```sh
chromakey-screen                 # start with the saved (or default) color
chromakey-screen -color '#FF00FF'
CHROMAKEY_DEBUG=1 chromakey-screen   # log input events to stderr
```

### License

Apache License 2.0 — see [LICENSE](LICENSE).

---

## 日本語

クロマキーパススルー用の汎用単色背景ウィンドウです([WiVRn](https://github.com/WiVRn/WiVRn)
のクライアントサイドクロマキーなど向け)。[Gio UI](https://gioui.org) 製の
単一 Go バイナリで、Wayland と X11 の両方でネイティブに動作します
(実行時に Wayland を優先し、X11 に自動フォールバック)。

VR 内でデスクトップウィンドウの背後にこの画面を置き、ヘッドセット側の
クロマキーを同じ色に設定すると、その色の部分がパススルーになります。

### 機能

- ウィンドウリサイズに追従する全面単色表示
- HSV スライダー・hex 入力(`#RRGGBB`)・ワンクリックのプリセット —
  スライダー主体の UI なので VR のレーザーポインタでも操作しやすい
- 現在色のスウォッチバー
- 背景クリックでパネルを表示、**Hide** ボタンか <kbd>Tab</kbd> で非表示に
  して純色のみの画面に(キーイング時の映り込み防止)。<kbd>Esc</kbd> で終了
- 最後に使った色は `~/.config/chromakey-screen/color` に保存され次回復元

### インストール

Go と一般的な Linux GUI 共有ライブラリ(libwayland, libX11, libxkbcommon,
libEGL)が必要です。

```sh
./install.sh                 # ~/.local にバイナリと .desktop を配置
PREFIX=/usr/local ./install.sh
```

.desktop エントリ(「クロマキースクリーン」)が入るので、WayVR ダッシュ
ボードの Applications タブなど XDG ランチャーから起動できます。

### 使い方

```sh
chromakey-screen                 # 保存済み(または既定)の色で起動
chromakey-screen -color '#FF00FF'
CHROMAKEY_DEBUG=1 chromakey-screen   # 入力イベントを stderr にログ出力
```

### ライセンス

Apache License 2.0 — [LICENSE](LICENSE) を参照してください。
