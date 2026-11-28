#!/bin/sh
# Build and test dependencies of the aarch64 build (CI and release), in a
# Debian trixie container: Arch Linux publishes no aarch64 image. Its Qt 6.8 is
# older than Omarchy's, so the interface built with it runs there.
set -eu
apt-get update
apt-get install -y --no-install-recommends cmake ninja-build g++ make binutils git \
  qt6-base-dev qt6-declarative-dev qt6-declarative-dev-tools qt6-svg-dev \
  qt6-tools-dev qt6-l10n-tools libgl-dev libvulkan-dev libxkbcommon-dev \
  qt6-svg-plugins qml6-module-qtquick qml6-module-qtquick-controls \
  qml6-module-qtquick-layouts qml6-module-qtquick-templates qml6-module-qtquick-window \
  qml6-module-qtquick-dialogs qml6-module-qtqml-workerscript
