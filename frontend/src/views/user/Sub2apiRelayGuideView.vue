<template>
  <AppLayout>
    <IllustratedTutorial eyebrow="SUB2API · 普通用户接入指南" title="怎么配置中转"
      intro="先拿到本站的 API 密钥，再选你正在使用的客户端。按图填写地址和模型，完成第一次连接。"
      version="客户端配置依据官方文档核对 · 更新于 2026-12-12"
      :hero-image="{ src: '/tutorials/relay/00-overview.svg', alt: '客户端通过本站 API 密钥和中转地址调用模型的流程', caption: '连接流程示意，密钥为占位内容' }"
      :sections="sections" :faqs="faqs" :actions="[{ label: '打开 API 密钥', to: '/keys' }, { label: '无限画布教程', to: '/canvas-guide' }]">
      <template #intro>
        <div class="relay-setup">
          <div><h2>把示例换成你自己的地址</h2><p>密钥不需要填进教程。下面只生成配置示例，请在自己电脑上替换占位密钥。</p></div>
          <div class="relay-fields">
            <label>中转 API 地址<input v-model="baseInput" type="url" :placeholder="siteBase" autocomplete="off" spellcheck="false" /></label>
            <label>模型 ID<input v-model="modelInput" placeholder="从本站分组的使用说明中复制" autocomplete="off" spellcheck="false" /></label>
          </div>
          <p v-if="!endpoints" class="relay-error" role="alert">请输入完整的 http:// 或 https:// API 地址，不要带密钥、查询参数或网页锚点。</p>
          <p v-else class="relay-address">OpenAI 兼容地址：<code>{{ endpoints.v1 }}</code> · Anthropic 地址：<code>{{ endpoints.root }}</code></p>
          <div class="relay-client-picker" role="group" aria-label="选择客户端教程"><button v-for="client in clients" :key="client.id" type="button" :aria-pressed="selected === client.id" @click="selected = client.id">{{ client.name }}</button></div>
          <p class="relay-selected">当前教程：{{ selectedName }}。换一个客户端，上下文中的地址会保留。</p>
        </div>
      </template>
    </IllustratedTutorial>
  </AppLayout>
</template>
<script setup lang="ts">
import { computed, ref } from 'vue'
import AppLayout from '@/components/layout/AppLayout.vue'
import IllustratedTutorial from '@/components/common/IllustratedTutorial.vue'
import { useAppStore } from '@/stores/app'
import { relayEndpoints, powershellString as ps, bashString as sh } from '@/utils/relayGuide'
import type { TutorialFaq, TutorialSection } from '@/types/tutorial'

const appStore = useAppStore()
const baseInput = ref('')
const modelInput = ref('')
const siteBase = computed(() => appStore.apiBaseUrl || window.location.origin)
const endpoints = computed(() => relayEndpoints(baseInput.value || siteBase.value))
const model = computed(() => modelInput.value.trim() || '替换为分组中的模型ID')
const clients = [
  { id: 'codex', name: 'Codex' }, { id: 'claude', name: 'Claude Code' }, { id: 'deepseek', name: 'DeepSeek Harness' },
  { id: 'cherry', name: 'Cherry Studio' }, { id: 'cline', name: 'Cline' }, { id: 'roo', name: 'Roo Code' }, { id: 'opencode', name: 'OpenCode' },
] as const
type ClientId = typeof clients[number]['id']
const selected = ref<ClientId>('codex')
const selectedName = computed(() => clients.find(client => client.id === selected.value)!.name)
const key = '替换为你的API密钥'
const image = (name: string, alt: string) => ({ src: `/tutorials/relay/${name}.svg`, alt, caption: '配置填写示意图，字段内容为占位信息；不同客户端版本布局可能略有差异。' })

const clientSection = computed<TutorialSection>(() => {
  const root = endpoints.value?.root || ''
  const v1 = endpoints.value?.v1 || ''
  const withExamples = (items: NonNullable<TutorialSection['snippets']>) => endpoints.value ? items : []
  const basic = { id: `relay-${selected.value}`, title: `配置 ${selectedName.value}`, intro: '选对协议、填对地址、用本站密钥与模型。模型支持范围以你的分组为准。' }
  switch (selected.value) {
    case 'codex': return { ...basic,
      steps: [
        { title: '准备 Codex 和支持 Responses 的密钥', body: '需要安装 Codex CLI。分组选支持 Responses API 的服务；只有 Chat Completions 的分组不能直接套用这份 Codex 配置。更省事的方式是打开本站「API 密钥 → 使用」，选择 Codex，复制按分组生成的配置。' },
        { title: '修改用户目录的 config.toml', body: 'Windows 文件在 %USERPROFILE%\\.codex\\config.toml；macOS / Linux 在 ~/.codex/config.toml。把下方配置合并到原文件，已有同名字段就修改，不要追加重复表。此配置必须放在用户目录，不能只写在项目的 .codex 中。' },
        { title: '在同一个终端设置密钥并启动', body: '选择适合系统的终端示例，把占位密钥换成自己的完整 API Key。env_key 写的是变量名，不是密钥本身。设置后在同一终端运行 codex，首次遇到授权提示按 CLI 引导选择 API 方式。' },
        { title: '检查连接', body: '在 Codex 中确认当前模型，然后发一句简单问候。本站「用量统计」出现对应请求，才说明请求经过中转。桌面版也读取用户配置，但从终端设置的环境变量未必传给已运行的桌面进程；桌面版优先使用本站「使用」弹窗给出的对应配置。' },
      ],
      image: image('02-codex', 'Codex 用户配置文件、Responses 地址和环境变量示意图'),
      snippets: withExamples([
        { label: '用户目录 .codex/config.toml', content: `model_provider = "sub2api"\nmodel = ${JSON.stringify(model.value)}\n\n[model_providers.sub2api]\nname = "Sub2API"\nbase_url = ${JSON.stringify(v1)}\nwire_api = "responses"\nenv_key = "SUB2API_API_KEY"\nrequires_openai_auth = false` },
        { label: 'Windows PowerShell：同一窗口启动 Codex', content: `$env:SUB2API_API_KEY = ${ps(key)}\ncodex` },
        { label: 'macOS / Linux 终端：同一窗口启动 Codex', content: `export SUB2API_API_KEY=${sh(key)}\ncodex` },
      ]),
      note: 'Codex 的 base_url 需要带 /v1；客户端会追加 /responses。不要写成 /v1/responses，也不要把密钥填进 env_key。这里的终端变量只对当前会话生效。',
      links: [{ label: 'Codex 官方配置文档', href: 'https://developers.openai.com/codex/config-advanced/' }],
    }
    case 'claude': return { ...basic,
      steps: [
        { title: '选支持 Anthropic Messages 的分组', body: '本站分组必须提供 Claude Code 所需的 Messages 接口和工具调用能力。OpenAI 分组能否转换为 Messages 取决于本站配置；不能仅凭模型名字判断。' },
        { title: '设置地址和密钥', body: '在 PowerShell 或 macOS / Linux 终端粘贴对应示例。ANTHROPIC_BASE_URL 填服务根地址，不要带 /v1/messages；ANTHROPIC_AUTH_TOKEN 填本站 API Key。已有其他服务的环境变量时，先检查是否会覆盖当前配置。' },
        { title: '启动并检查当前模型', body: '在同一终端启动 claude，模型 ID 用本站分组的说明。进入后可用 /status 检查当前状态。成功发送一句话后到本站查看用量；密钥和环境变量不会自动把其他服务的付费账户转为本站额度。' },
        { title: '想长期保存时', body: '可将示例的三个环境字段合并到用户 ~/.claude/settings.json 的 env 中。Windows 对应 %USERPROFILE%\\.claude\\settings.json。保留文件原来的其他设置，保存后重新打开客户端。' },
      ],
      image: image('03-claude', 'Claude Code 根地址、认证环境变量和模型示意图'),
      snippets: withExamples([
        { label: 'Windows PowerShell：启动 Claude Code', content: `$env:ANTHROPIC_BASE_URL = ${ps(root)}\n$env:ANTHROPIC_AUTH_TOKEN = ${ps(key)}\nclaude --model ${ps(model.value)}` },
        { label: 'macOS / Linux：启动 Claude Code', content: `export ANTHROPIC_BASE_URL=${sh(root)}\nexport ANTHROPIC_AUTH_TOKEN=${sh(key)}\nclaude --model ${sh(model.value)}` },
        { label: '可选：合并到 .claude/settings.json', content: JSON.stringify({ env: { ANTHROPIC_BASE_URL: root, ANTHROPIC_AUTH_TOKEN: key, ANTHROPIC_MODEL: model.value } }, null, 2) },
      ]), note: 'Claude Code 的地址不带 /v1，和 Codex 的填写方式不同。首次使用前请把模型 ID 替换成分组实际允许的值。',
      links: [{ label: 'Claude Code 官方网关文档', href: 'https://code.claude.com/docs/en/llm-gateway' }],
    }
    case 'deepseek': return { ...basic,
      steps: [
        { title: '进入「设置 → 模型」', body: '使用已安装的 DeepSeek Harness 打开设置，再进入模型页。不要只在默认 DeepSeek API 卡片填本站密钥，默认卡片仍可能连接 DeepSeek 官方地址。' },
        { title: '点「添加模型提供商 → 自定义模型 API」', body: 'Provider ID 用小写，例如 sub2api。显示名称写“本站中转”，API 地址填写下方地址，API Key 填本站密钥。协议按分组选择 OpenAI Chat Completions、OpenAI Responses 或 Anthropic Messages。' },
        { title: '添加模型并保存', body: '点「获取可用模型」，勾选需要的模型并「更新列表」，再保存提供商。列表发现失败时可手动添加准确模型 ID；这一步不会自动开通分组权限。' },
        { title: '在新会话选择本站提供商的模型', body: '保存后新建会话，在模型选择器里选 sub2api 下的模型。旧会话可能沿用之前的模型。若使用某个桌面封装版本，入口名称以它的设置页为准，核心仍是自定义地址、协议、密钥和模型。' },
      ],
      image: image('04-deepseek', 'DeepSeek Harness 自定义模型 API 配置字段示意图'),
      snippets: withExamples([{ label: 'DeepSeek Harness：填写对照', content: `Provider ID: sub2api\n显示名称: 本站中转\nAPI 地址（OpenAI 协议）: ${v1}\nAPI 地址（Anthropic 协议）: ${root}\nAPI 协议: 按分组选择对应协议\nAPI Key: ${key}\n模型 ID: ${model.value}` }]),
      note: 'DeepSeek Harness 是客户端名字，不等于只能用 DeepSeek 模型。可用模型和工具能力由本站分组决定；不要把其他客户端的环境变量当成 Harness 的通用配置。',
      links: [{ label: 'DeepSeek Harness 官方模型配置指南', href: 'https://github.com/deepseek-ai/deepseek-harness/blob/master/docs/user/guide/providers.zh.md' }],
    }
    case 'cherry': return { ...basic,
      steps: [
        { title: '进入设置，添加模型服务', body: '在 Cherry Studio 的模型服务中添加一个自定义服务，服务类型选择 OpenAI 兼容。名称写“本站中转”，不要只修改某个官方服务的 API Key 而保留官方地址。' },
        { title: '填 API 地址和密钥', body: `API 地址使用 ${v1 || '本站地址/v1'}，API Key 使用本站密钥。核对客户端实际拼接的路径，避免出现 /v1/v1。` },
        { title: '添加模型并选择', body: '获取模型列表，或手动添加本站提供的模型 ID。启用该服务，返回聊天页，在助手的模型选择器中选“本站中转”下的模型，再发送测试消息。' },
      ], image: image('05-compatible', 'OpenAI 兼容客户端的服务类型、地址、密钥与模型填写示意图'),
      snippets: withExamples([{ label: 'Cherry Studio：填写对照', content: `服务类型: OpenAI 兼容\n服务名称: 本站中转\nAPI 地址: ${v1}\nAPI Key: ${key}\n模型 ID: ${model.value}` }]),
      links: [{ label: 'Cherry Studio 官方文档', href: 'https://docs.cherry-ai.com/' }],
    }
    case 'cline':
    case 'roo': return { ...basic,
      steps: [
        { title: `打开 ${selectedName.value} 的设置`, body: '在 VS Code 中打开插件面板，进入设置或 API 配置。API Provider 选择 OpenAI Compatible，而不是只填写 OpenAI 官方密钥。' },
        { title: '填写 Base URL、API Key 和 Model ID', body: `Base URL 使用 ${v1 || '本站地址/v1'}，API Key 填本站密钥，Model ID 填分组提供的准确名称。有 Responses 选项时仅在分组支持该协议时启用；常规兼容模式使用 Chat Completions。` },
        { title: '保存并开始新任务', body: '先测试一句问候，确认能回复后再操作代码。多配置或 Plan / Act 分开配置的版本，需要检查当前模式使用的提供商，避免只改了另一个模式。' },
      ], image: image('05-compatible', `${selectedName.value} 的 OpenAI Compatible 配置字段示意图`),
      snippets: withExamples([{ label: `${selectedName.value}：填写对照`, content: `API Provider: OpenAI Compatible\nBase URL: ${v1}\nAPI Key: ${key}\nModel ID: ${model.value}` }]),
      note: '编程插件需要模型支持工具调用。能在普通聊天中回答，不代表具备读取文件、编辑代码等全部工具能力。',
      links: [{ label: `${selectedName.value} 官方文档`, href: selected.value === 'cline' ? 'https://docs.cline.bot/provider-config/openai-compatible' : 'https://docs.roocode.com/providers/openai-compatible' }],
    }
    case 'opencode': return { ...basic,
      steps: [
        { title: '打开提供商或连接设置', body: '启动 OpenCode，进入提供商配置；终端版本可从连接流程（如 /connect）选择自定义提供商。不同版本的配置文件字段变化较大，请先看当前版本的官方配置说明。' },
        { title: '添加 OpenAI 兼容的自定义服务', body: '提供商名称设为 sub2api，使用 OpenAI 兼容协议或适配包，Base URL 填带 /v1 的本站地址，认证密钥填本站 API Key；不要只连接 OpenAI 官方账户。' },
        { title: '添加模型，切换后发送测试', body: '自定义提供商里登记模型 ID，模型选择器通常以“提供商 ID / 模型 ID”识别，例如 sub2api/模型ID。选择它后新建任务，确认本站用量出现记录。' },
      ], image: image('06-opencode', 'OpenCode 自定义提供商、兼容地址和模型选择示意图'),
      snippets: withExamples([{ label: 'OpenCode：填写对照', content: `提供商 ID: sub2api\n协议 / 适配包: OpenAI 兼容\nBase URL: ${v1}\nAPI Key: ${key}\n模型 ID: ${model.value}\n选择模型: sub2api/${model.value}` }]),
      note: 'OpenCode 新旧版本的配置字段可能不同，避免把不匹配版本的整份 JSON 覆盖进现有配置。官方提供商文档中的自定义地址、认证和模型字段是核对依据。',
      links: [{ label: 'OpenCode 官方提供商文档', href: 'https://opencode.ai/docs/providers/' }],
    }
  }
})

const sections = computed<TutorialSection[]>(() => [
  { id: 'relay-ready', title: '准备本站密钥和分组', intro: '无论用哪个客户端，都先完成这一步。', steps: [
    { title: '在「API 密钥」创建自己的 Key', body: '登录本站，点击左侧「API 密钥 → 创建」。给密钥起名字，并选择客户端需要的分组。Codex 需要 Responses，Claude Code 需要 Messages，普通 OpenAI 兼容聊天通常使用 Chat Completions。' },
    { title: '复制完整密钥和 API 端点', body: '创建后复制完整 API Key。API 地址用密钥页的 API 端点或管理员给的地址，不能一律假设等于当前网页登录域名。教程上方默认优先使用本站公开的 API 地址，你也可以手动改。' },
    { title: '打开密钥旁的「使用」', body: '本站会按密钥所属分组展示可用客户端配置。已有模板时优先照着它填写，再用本页看图理解每个字段。模型 ID 要复制完整，保留前缀和大小写。' },
  ], image: image('01-ready', '创建 API 密钥、选择分组、复制地址并打开使用说明'), note: '网页账号密码用于登录本站，API Key 用于客户端调用。不同分组的密钥、模型和协议可能不同；客户端能填写某个模型，不代表你的分组已经开放它。' },
  clientSection.value,
  { id: 'relay-check', title: '确认配置成功', intro: '先验证连接，再开始正式使用。', steps: [
    { title: '看客户端选择了哪家服务', body: '确认提供商是本站中转、模型 ID 正确。旧会话或其他模式可能还使用之前的服务，必要时新建会话。' },
    { title: '发送一句简单测试消息', body: '例如“你好，请用一句话介绍你能做什么”。这会产生正常 API 用量；不用一上来让客户端生成大量代码或图片。' },
    { title: '到本站「用量统计」核对', body: '按测试时间查看记录、模型和消耗。客户端有回复且本站出现对应请求，说明连接已通过本站。只有模型列表拉取成功，还不能证明所有推理接口和工具调用都可用。' },
  ], image: image('07-check', '发送测试消息后到用量统计核对请求的流程图'), note: '不要把真实密钥发到群聊或截图里。反馈问题时提供客户端名称、时间、状态码和脱敏报错即可。' },
])
const faqs: TutorialFaq[] = [
  { question: '401：密钥无效或没有认证？', answer: '检查是否粘贴完整 API Key、是否有空格或换行、密钥是否有效；确认客户端请求的地址是本站。Codex 的 env_key 是环境变量名，必须在同一启动环境里设置对应变量。' },
  { question: '403：没有权限或分组不支持？', answer: '核对密钥所属分组、额度和模型权限。Codex、Claude Code 与普通聊天可能使用不同协议，需要分组支持。选择模型的界面不会自动授予权限。' },
  { question: '404：为什么一直找不到接口？', answer: 'Codex、OpenAI 兼容客户端通常用带 /v1 的地址；Claude Code 用根地址。检查是否拼成 /v1/v1，或把 /responses、/chat/completions、/messages 填进了 Base URL。若密钥的「使用」说明提供专用前缀，以该说明为准。' },
  { question: '模型找不到，或聊天能用但编程不能用？', answer: '检查模型 ID 的大小写与前缀，确认当前分组开放了它。编程客户端还需要工具调用及对应协议支持，普通聊天能回复不代表所有编程功能都兼容。' },
  { question: '额度不足、429 或连接超时？', answer: '额度不足先查看余额或订阅。429 检查分组并发和频率限制，稍后再试；超时先确认地址可达，检查本站记录后重试，避免重复提交任务。' },
  { question: '改了配置，客户端为什么还在走旧服务？', answer: '退出并重新打开客户端，再检查当前提供商和模型。终端环境变量仅对该终端及它启动的进程生效，桌面程序、旧会话、Plan / Act 配置或其他配置工具可能仍使用旧设置。' },
]
</script>
<style scoped>
.relay-setup{margin:28px 0 0;padding:24px;border:1px solid #dce7e5;border-radius:12px;background:#f5faf8;color:#203b35}.relay-setup h2{font-size:18px;font-weight:700;margin:0 0 8px}.relay-setup p{font-size:13px;line-height:1.85;color:#596e68}.relay-fields{display:grid;grid-template-columns:1fr 1fr;gap:16px;margin-top:18px}.relay-fields label{display:grid;gap:7px;font-size:13px;font-weight:650}.relay-fields input{min-width:0;width:100%;border:1px solid #c9dcd4;border-radius:7px;background:white;padding:10px 12px;color:#213c34;font-size:13px;font-weight:400}.relay-fields input:focus{outline:2px solid #087e73;outline-offset:2px}.relay-address code{overflow-wrap:anywhere}.relay-client-picker{display:flex;flex-wrap:wrap;gap:9px;margin-top:20px}.relay-client-picker button{padding:9px 14px;border:1px solid #cbded5;border-radius:7px;background:white;font-size:13px;color:#3b5b50}.relay-client-picker button[aria-pressed=true]{background:#087e73;border-color:#087e73;color:white}.relay-client-picker button:focus-visible{outline:2px solid #087e73;outline-offset:3px}.relay-error{color:#b83939!important}.relay-selected{margin:12px 0 0}
:global(.dark) .relay-setup{background:#203932;border-color:#344d47;color:#e1eeeb}:global(.dark) .relay-setup p{color:#a8bfba}:global(.dark) .relay-fields input,:global(.dark) .relay-client-picker button{background:#192c28;border-color:#486459;color:#d4e9df}:global(.dark) .relay-client-picker button[aria-pressed=true]{background:#087e73;color:white}
@media(max-width:760px){.relay-setup{padding:18px}.relay-fields{grid-template-columns:1fr}.relay-client-picker button{padding:8px 10px}}
</style>
