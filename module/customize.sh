if [ "$ARCH" != arm64 ]; then
  abort "This module requires Android arm64."
fi
set_perm "$MODPATH/keyfix" 0 0 0755
