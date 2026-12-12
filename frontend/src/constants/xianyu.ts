/**
 * 二开店铺销售模块开关。
 *
 * 店铺销售是相对官方上游的二开增量，不由 public settings 驱动，
 * 因此用编译期常量控制，改一行即可整体开关。关闭时：
 *
 *   - 侧边栏对应菜单项不渲染（AppSidebar.vue 的 featureFlag）
 *   - 对应路由不注册，直接访问 URL 落到 NotFound（router/index.ts）
 *
 * 闲鱼手动充值模块已移除；店铺销售仍使用共享的充值条款确认。
 */

/** 店铺销售：用户端「店铺销售」（catfk.com iframe），保留作为自动充值渠道。 */
export const XIANYU_STORE_ENABLED = true
