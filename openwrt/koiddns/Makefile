#
# OpenWrt package for the koiddns binary.
# Symlink into the build tree:
#   ln -sfn /path/to/koiddns/openwrt/koiddns /mdata/openwrt/package/koiddns
#

include $(TOPDIR)/rules.mk

PKG_NAME:=koiddns
PKG_VERSION:=1.2.0
PKG_RELEASE:=1

PKG_MAINTAINER:=imwxx <imwxx@users.noreply.github.com>
PKG_LICENSE:=MIT
PKG_BUILD_DEPENDS:=golang/host
PKG_BUILD_PARALLEL:=1
PKG_BUILD_FLAGS:=no-mips16

GO_PKG:=github.com/imwxx/koiddns
GO_PKG_BUILD_PKG:=github.com/imwxx/koiddns/cmd

KOIDDNS_SRC:=$(CURDIR)/../..

include $(INCLUDE_DIR)/package.mk
include $(TOPDIR)/feeds/packages/lang/golang/golang-package.mk

define Package/koiddns
  SECTION:=net
  CATEGORY:=Network
  SUBMENU:=IP Addresses and Names
  TITLE:=Dynamic DNS client for Aliyun and Tencent Cloud
  URL:=https://github.com/imwxx/koiddns
  DEPENDS:=$(GO_ARCH_DEPENDS)
endef

define Package/koiddns/description
  Polls the public IPv4 address and updates Aliyun / Tencent Cloud DNS records.
endef

define Package/koiddns/conffiles
/etc/config/koiddns
endef

define Build/Prepare
	mkdir -p $(PKG_BUILD_DIR)
	$(CP) $(KOIDDNS_SRC)/go.mod $(KOIDDNS_SRC)/go.sum $(PKG_BUILD_DIR)/
	$(CP) -a $(KOIDDNS_SRC)/cmd $(KOIDDNS_SRC)/config $(KOIDDNS_SRC)/dns $(KOIDDNS_SRC)/util $(PKG_BUILD_DIR)/
endef

define Package/koiddns/install
	$(INSTALL_DIR) $(1)/usr/bin $(1)/etc/config
	$(INSTALL_BIN) $(GO_PKG_BUILD_BIN_DIR)/cmd $(1)/usr/bin/koiddns
	$(INSTALL_DATA) $(KOIDDNS_SRC)/luci-app-koiddns/root/etc/config/koiddns $(1)/etc/config/koiddns
endef

$(eval $(call GoPackage,koiddns))
$(eval $(call BuildPackage,koiddns))
