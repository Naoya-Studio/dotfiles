#!/bin/sh
#
# AI agent global rules
#
# Links shared global AI rules (GEMINI.md) into ~/.gemini/

GEMINI_DIR="$HOME/.gemini"
DOTFILES_GEMINI_MD="$HOME/dotfiles/ai/gemini/GEMINI.md"

if [ -f "$DOTFILES_GEMINI_MD" ]; then
  mkdir -p "$GEMINI_DIR"

  if [ -L "$GEMINI_DIR/GEMINI.md" ] && [ "$(readlink "$GEMINI_DIR/GEMINI.md")" = "$DOTFILES_GEMINI_MD" ]; then
    exit 0
  fi

  if [ -e "$GEMINI_DIR/GEMINI.md" ] || [ -L "$GEMINI_DIR/GEMINI.md" ]; then
    echo "  Backing up existing GEMINI.md"
    mv "$GEMINI_DIR/GEMINI.md" "$GEMINI_DIR/GEMINI.md.backup"
  fi

  echo "  Linking GEMINI.md"
  ln -s "$DOTFILES_GEMINI_MD" "$GEMINI_DIR/GEMINI.md"
fi

exit 0
