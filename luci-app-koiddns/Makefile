# SPDX-License-Identifier: GPL-2.0-only
#
# LuCI app for KoidDNS — targets OpenWrt 25.12+ (JS client LuCI).

include $(TOPDIR)/rules.mk

LUCI_TITLE:=LuCI support for KoidDNS
LUCI_DESCRIPTION:=Web UI for KoidDNS (Aliyun / Tencent Cloud dynamic DNS).
LUCI_DEPENDS:=+luci-base +koiddns
LUCI_PKGARCH:=all

PKG_LICENSE:=GPL-2.0-only
PKG_MAINTAINER:=imwxx <imwxx@users.noreply.github.com>

define Package/luci-app-koiddns/conffiles
/etc/config/koiddns
endef

include $(TOPDIR)/feeds/luci/luci.mk

# call BuildPackage - OpenWrt buildroot signature

