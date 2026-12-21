local wezterm = require "wezterm"
local config = wezterm.config_builder()

-- 既定は COMSPEC(=cmd.exe) が選ばれるため、PowerShell 7 を明示する
-- starship は $PROFILE (Documents\PowerShell\...) で初期化される
config.default_prog = { "pwsh" }

-- Ctrl+- を3回押した状態(13 - 3)を保存
config.font_size = 10

-- フォントを小さくした分、初期ウィンドウを大きくする
config.initial_cols = 100
config.initial_rows = 30

-- 描画ループの上限（CPU/発熱対策の試験値）
config.max_fps = 20

-- Windows 標準のタイトルバーを消し、最小化/最大化/閉じるをタブバー内に置く
config.window_decorations = "INTEGRATED_BUTTONS"

-- タブ1つのときもタイトルバー（ボタンを置いている帯）は残す
config.hide_tab_bar_if_only_one_tab = false

-- タブバーの右端にある「+」（新規タブ）を非表示
-- ※各タブの「×」を消す設定 (show_tab_close_button_in_tab_bar) はこのビルドに存在しない
config.show_new_tab_button_in_tab_bar = false

return config
