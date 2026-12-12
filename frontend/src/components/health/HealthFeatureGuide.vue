<template>
  <details class="rounded-2xl border border-emerald-200 bg-emerald-50/50 p-4 text-sm text-gray-700 dark:border-emerald-900 dark:bg-emerald-900/10 dark:text-dark-200">
    <summary class="cursor-pointer font-semibold">功能说明：自动分组巡检与被动监控怎么用？</summary>
    <div class="mt-4 space-y-3 leading-7">
      <p><strong>自动分组巡检：</strong>按配置检查分组与模型的可用性，帮助发现失效来源、不可用模型和分组无可用来源的问题。超管可设置范围、频率与预算，也可手动测试；普通用户可查看分组结果，选择模型和费用上限后确认付费测试。</p>
      <p><strong>测试费用：</strong>生成测试会消耗真实 token。用户测试完成后显示输入 / 输出 token、实际扣费和退回金额；超管显示本次 token 与可计价费用。上游未回报用量或模型缺少价格时会标注不完整，不能把未知成本当作免费。</p>
      <p><strong>被动监控：</strong>利用已有真实请求的首字耗时与错误信息检测异常，不额外发送探测请求。系统结合连续超阈值、硬上限与全局保护暂停异常来源；403、503 按错误策略暂停并切换，模型不存在时在本地拒绝无效请求。</p>
      <p><strong>用户怎么查看：</strong>在本页“我的被动监控”切换首字耗时、404、503、403，查看时间、密钥名、阈值和实际处置。记录仅属于当前用户，平台内部来源信息不会展示。</p>
    </div>
  </details>
</template>
