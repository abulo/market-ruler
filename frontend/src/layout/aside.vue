<template>
  <div class="page-aside"></div>
</template>

<script setup lang="ts">
defineOptions({
  name: 'LayoutAside',
})
</script>


<style lang="scss">
.layout-aside-inner {
  height: 100%;
  overflow: hidden;
}
.page-aside {
  display: flex;
  flex-direction: column;
  height: 100%;
  overflow: hidden;
  .nav-top {
    flex-shrink: 0;
    padding: 16px 0;
    text-align: center;
    background-color: var(--vxe-ui-market-layout-background-color);
    box-shadow: inset 0px 12px 8px -8px rgba(0,0,0,.12);
  }
  .nav-menu {
    flex-grow: 1;
    border-top: 1px solid var(--vxe-ui-market-layout-border-color);
    overflow-x: hidden;
    overflow-y: auto;
  }
  .nav-menu-inner {
    min-height: 100%;
  }
  .search-input {
    width: 21em;
  }
}

.vxe-menu--item-link-title {
  position: relative;
  height: 100%;
  line-height: var(--vxe-ui-menu-current-item-height);
}

.nav-item-enterprise-icon,
.nav-item-plugin-icon,
.nav-item-template-icon,
.nav-item-process-icon {
  position: absolute;
  top: 50%;
  line-height: 1em;
  padding: 0.2em 0.5em;
  border-radius: 4px;
  transform: rotate(-7deg) translate(0.5em, -50%);
  user-select: none;
  &::after {
    content: "";
    position: absolute;
    left: -0.75em;
    top: 50%;
    transform: translateY(-50%);
    border: 0.4em solid transparent;
  }
}
.nav-item-enterprise-icon {
  color: #333;
  background-color: #f5c28f;
  &::after {
    border-right-color: #f5c28f;
  }
}
.nav-item-plugin-icon,
.nav-item-template-icon {
  color: #efebeb;
  background-color: #3eb910;
  &::after {
    border-right-color: #3eb910;
  }
}
.nav-item-process-icon {
  color: #fff;
  background-color: #f7d3d3;
  &::after {
    border-right-color: #f7d3d3;
  }
}

.nav-search-wrapper {
  --vxe-ui-tree-node-padding: 16px;
  width: 600px;
  overflow: auto;
  border-radius: 4px;
  border: 1px solid var(--vxe-ui-market-layout-border-color);
  background-color: var(--vxe-ui-market-layout-background-color);
  box-shadow: 0 0 6px 2px rgba(0, 0, 0, 0.1);
}
.nav-search-header {
  padding: 8px 16px 8px 16px;
}
.nav-search-result {
  text-align: right;
  color: var(--vxe-ui-input-placeholder-color);
  padding: 8px 16px 8px 16px;
}
.nav-search-empty {
  padding: 40px 16px;
  text-align: center;
  word-break: break-all;
}
</style>

