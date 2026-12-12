<template>
  <main class="tutorial">
    <header class="tutorial-hero">
      <div><p class="tutorial-eyebrow">{{ eyebrow }}</p><h1>{{ title }}</h1><p class="tutorial-lead">{{ intro }}</p>
        <div class="tutorial-actions"><router-link v-for="link in actions" :key="link.to" :to="link.to">{{ link.label }} ↗</router-link><a :href="`#${sections[0]?.id}`">从第一步开始 ↓</a></div>
        <p class="tutorial-version">{{ version }}</p>
      </div>
      <button class="tutorial-hero-image" type="button" :aria-label="`放大查看：${heroImage.alt}`" @click="preview = heroImage"><img :src="heroImage.src" :alt="heroImage.alt" /><span>点击图片放大查看</span></button>
    </header>
    <slot name="intro" />
    <div class="tutorial-layout">
      <nav class="tutorial-toc" aria-label="教程目录"><strong>跟着做</strong><a v-for="(section, index) in sections" :key="section.id" :href="`#${section.id}`"><span>{{ String(index + 1).padStart(2, '0') }}</span>{{ section.title }}</a><a v-if="faqs.length" href="#tutorial-faq"><span>?</span>遇到问题怎么办</a></nav>
      <article class="tutorial-content">
        <section v-for="(section, index) in sections" :id="section.id" :key="section.id" class="tutorial-section">
          <div class="tutorial-heading"><span>{{ String(index + 1).padStart(2, '0') }}</span><div><h2>{{ section.title }}</h2><p>{{ section.intro }}</p></div></div>
          <ol v-if="section.steps?.length" class="tutorial-steps"><li v-for="step in section.steps" :key="step.title"><h3>{{ step.title }}</h3><p>{{ step.body }}</p></li></ol>
          <figure v-if="section.image" class="tutorial-figure"><button type="button" :aria-label="`放大查看：${section.image.alt}`" @click="preview = section.image"><img :src="section.image.src" :alt="section.image.alt" loading="lazy" /></button><figcaption>{{ section.image.caption }} <span>点击放大 ↗</span></figcaption></figure>
          <p v-if="section.note" class="tutorial-note">{{ section.note }}</p>
          <div v-for="snippet in section.snippets" :key="snippet.label" class="tutorial-code"><div><strong>{{ snippet.label }}</strong><button type="button" :aria-label="`复制${snippet.label}`" @click="copy(snippet.content)">复制示例</button></div><pre><code>{{ snippet.content }}</code></pre></div>
          <div v-if="section.links?.length" class="tutorial-sources"><a v-for="link in section.links" :key="link.href" :href="link.href" target="_blank" rel="noopener noreferrer">{{ link.label }} ↗</a></div>
        </section>
        <section v-if="faqs.length" id="tutorial-faq" class="tutorial-section"><div class="tutorial-heading"><span>?</span><div><h2>遇到问题怎么办</h2><p>先看报错，再按下面的顺序检查。</p></div></div><details v-for="faq in faqs" :key="faq.question" class="tutorial-faq"><summary>{{ faq.question }}</summary><p>{{ faq.answer }}</p></details></section>
        <footer class="tutorial-footer">{{ version }} · 配图中的密钥和账号均为演示信息</footer>
      </article>
    </div>
    <p class="sr-only" role="status" aria-live="polite">{{ copyStatus }}</p>
    <BaseDialog :show="!!preview" :title="preview?.alt || '教程配图'" width="extra-wide" :close-on-click-outside="true" @close="preview = null"><img v-if="preview" :src="preview.src" :alt="preview.alt" class="tutorial-preview" /><p>{{ preview?.caption }}</p></BaseDialog>
  </main>
</template>
<script setup lang="ts">
import { ref } from 'vue'
import BaseDialog from '@/components/common/BaseDialog.vue'
import { useAppStore } from '@/stores/app'
import type { TutorialFaq, TutorialSection } from '@/types/tutorial'
withDefaults(defineProps<{ eyebrow: string; title: string; intro: string; version: string; heroImage: NonNullable<TutorialSection['image']>; sections: TutorialSection[]; faqs?: TutorialFaq[]; actions?: { label: string; to: string }[] }>(), { faqs: () => [], actions: () => [] })
const appStore = useAppStore()
const preview = ref<TutorialSection['image'] | null>(null)
const copyStatus = ref('')
async function copy(content: string) {
  try { await navigator.clipboard.writeText(content); copyStatus.value = '示例已复制，请替换示例密钥和模型 ID'; appStore.showSuccess(copyStatus.value) }
  catch { copyStatus.value = '复制失败，请选中代码手动复制'; appStore.showError(copyStatus.value) }
}
</script>
<style scoped>
.tutorial{--guide-ink:#172d32;--guide-muted:#5b7075;--guide-accent:#087e73;--guide-line:#dce7e5;--guide-panel:#fff;--guide-wash:#f2f8f6;max-width:1320px;margin:0 auto;padding:24px 24px 64px;color:var(--guide-ink)}
.tutorial-hero{display:grid;grid-template-columns:1fr 1fr;gap:36px;align-items:center;padding:20px 0 36px;border-bottom:1px solid var(--guide-line)}.tutorial-eyebrow{color:var(--guide-accent);font-size:12px;font-weight:700;letter-spacing:1px}.tutorial h1{font-size:clamp(28px,3vw,38px);line-height:1.3;margin:12px 0 16px;font-weight:750}.tutorial-lead{font-size:16px;line-height:1.9;color:var(--guide-muted)}
.tutorial-actions{display:flex;flex-wrap:wrap;gap:10px;margin-top:24px}.tutorial-actions a{padding:10px 14px;border:1px solid var(--guide-line);border-radius:8px;font-size:13px;font-weight:650;text-decoration:none;color:var(--guide-accent)}.tutorial-actions a:first-child{background:var(--guide-accent);color:#fff;border-color:var(--guide-accent)}.tutorial-version{font-size:12px;line-height:1.7;color:var(--guide-muted);margin-top:18px}.tutorial-hero-image{min-width:0;border:1px solid var(--guide-line);border-radius:12px;overflow:hidden;background:var(--guide-wash);cursor:zoom-in}.tutorial-hero-image img{display:block;width:100%}.tutorial-hero-image>span{display:block;text-align:right;padding:8px 12px;font-size:11px;color:var(--guide-muted)}
.tutorial-layout{display:grid;grid-template-columns:180px minmax(0,1fr);gap:40px;margin-top:36px}.tutorial-toc{position:sticky;top:24px;align-self:start;display:grid;gap:12px;font-size:13px}.tutorial-toc strong{margin-bottom:4px}.tutorial-toc a{display:flex;align-items:flex-start;gap:8px;color:var(--guide-muted);text-decoration:none;line-height:1.6}.tutorial-toc a span{color:var(--guide-accent);font-size:11px;min-width:20px;padding-top:2px}.tutorial-toc a:hover{color:var(--guide-accent)}
.tutorial-content{min-width:0}.tutorial-section{scroll-margin-top:24px;padding-bottom:42px}.tutorial-heading{display:flex;gap:14px;margin-bottom:22px}.tutorial-heading>span{display:grid;place-items:center;align-self:start;min-width:32px;height:32px;border-radius:8px;background:var(--guide-wash);color:var(--guide-accent);font-size:12px;font-weight:700}.tutorial-heading h2{font-size:24px;font-weight:700;margin:0 0 6px;line-height:1.4}.tutorial-heading p{font-size:14px;color:var(--guide-muted);line-height:1.8;margin:0}
.tutorial-steps{counter-reset:guide-step;list-style:none;padding:0;margin:0 0 22px;display:grid;gap:16px}.tutorial-steps li{counter-increment:guide-step;position:relative;padding-left:34px}.tutorial-steps li:before{content:counter(guide-step);position:absolute;left:0;top:1px;display:grid;place-items:center;width:23px;height:23px;border:1px solid var(--guide-line);border-radius:50%;font-size:11px;color:var(--guide-accent);font-weight:700}.tutorial-steps h3{font-size:15px;font-weight:700;margin:0 0 5px}.tutorial-steps p{font-size:14px;line-height:1.9;color:var(--guide-muted);margin:0;white-space:pre-line}
.tutorial-figure{margin:20px 0;border:1px solid var(--guide-line);border-radius:10px;overflow:hidden;background:var(--guide-panel)}.tutorial-figure button{display:block;width:100%;cursor:zoom-in}.tutorial-figure img{display:block;width:100%;height:auto}.tutorial-figure figcaption{display:flex;justify-content:space-between;gap:10px;padding:12px 14px;font-size:12px;line-height:1.7;color:var(--guide-muted);border-top:1px solid var(--guide-line)}.tutorial-figure figcaption span{flex-shrink:0;color:var(--guide-accent)}
.tutorial-note{background:var(--guide-wash);border-left:3px solid var(--guide-accent);padding:13px 16px;font-size:13px;line-height:1.9;color:var(--guide-ink);border-radius:0 7px 7px 0;white-space:pre-line}.tutorial-code{margin-top:16px;border:1px solid var(--guide-line);border-radius:9px;overflow:hidden}.tutorial-code>div{display:flex;align-items:center;justify-content:space-between;gap:12px;padding:10px 14px;background:var(--guide-wash);font-size:12px}.tutorial-code button{color:var(--guide-accent);font-weight:650}.tutorial-code pre{margin:0;padding:16px;background:var(--guide-panel);overflow-x:auto;font-size:12px;line-height:1.85;tab-size:2}.tutorial-code code{font-family:ui-monospace,SFMono-Regular,Consolas,monospace}.tutorial-sources{display:flex;flex-wrap:wrap;gap:16px;margin-top:14px;font-size:12px;color:var(--guide-accent)}
.tutorial-faq{padding:16px 0;border-bottom:1px solid var(--guide-line)}.tutorial-faq summary{font-size:14px;font-weight:650;cursor:pointer}.tutorial-faq p{font-size:14px;line-height:1.9;color:var(--guide-muted);margin:12px 0 0}.tutorial-footer{font-size:12px;color:var(--guide-muted);border-top:1px solid var(--guide-line);padding-top:20px;line-height:1.8}.tutorial-preview{display:block;width:100%;height:auto}.tutorial button:focus-visible,.tutorial a:focus-visible{outline:2px solid var(--guide-accent);outline-offset:4px}
:global(.dark) .tutorial{--guide-ink:#e1eeeb;--guide-muted:#a8bfba;--guide-accent:#55cbb8;--guide-line:#344d47;--guide-panel:#192c28;--guide-wash:#203932}
@media(max-width:1000px){.tutorial{padding:16px 8px 40px}.tutorial-hero{gap:24px}.tutorial-layout{grid-template-columns:145px minmax(0,1fr);gap:24px}}
@media(max-width:760px){.tutorial-hero{grid-template-columns:1fr;padding-top:6px;gap:20px}.tutorial-layout{display:block;margin-top:24px}.tutorial-toc{position:static;display:flex;flex-wrap:wrap;gap:10px;margin-bottom:28px;padding-bottom:18px;border-bottom:1px solid var(--guide-line)}.tutorial-toc strong{width:100%}.tutorial-toc a{padding:5px 8px;border:1px solid var(--guide-line);border-radius:6px;font-size:12px}.tutorial-heading h2{font-size:21px}.tutorial-figure figcaption{display:block}.tutorial-figure figcaption span{display:block;margin-top:4px}.tutorial-section{padding-bottom:32px}}
</style>
