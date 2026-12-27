import { defineConfig } from 'vitepress'
import { renderMermaidSVG } from 'beautiful-mermaid'

const repo = 'https://github.com/zhangfanhang/fan-api'
const base = '/fan-api/'

export default defineConfig({
  lang: 'zh-CN',
  title: 'fan-api',
  description: '给前端开发者的 Go 模型网关学习手册',
  base,
  head: [['link', { rel: 'icon', href: base + 'logo.svg', type: 'image/svg+xml' }]],
  lastUpdated: true,
  sitemap: {
    hostname: 'https://zhangfanhang.github.io',
    transformItems: (items) =>
      items.map((item) => ({ ...item, url: base + item.url.replace(/^\//, '') })),
  },
  themeConfig: {
    logo: '/logo.svg',
    nav: [
      { text: '首页', link: '/' },
      { text: '学习手册', link: '/README' },
      { text: 'API 参考', link: '/api' },
      { text: '源码导读', link: '/learning' },
    ],
    socialLinks: [{ icon: 'github', link: repo }],
    sidebar: [
      {
        text: '快速入门',
        items: [
          { text: '手册总览', link: '/README' },
          { text: '安装、运行和部署', link: '/setup' },
          { text: '控制台实操', link: '/console' },
        ],
      },
      {
        text: '深入网关',
        items: [
          { text: 'HTTP API 与模型配置', link: '/api' },
          { text: '计费、限流与 SQL', link: '/billing' },
          { text: '源码导读与验证练习', link: '/learning' },
          { text: '排障与运维', link: '/operations' },
        ],
      },
    ],
    search: {
      provider: 'local',
      options: {
        miniSearch: {
          options: {
            tokenize: (text: string) =>
              text.toLowerCase().match(/[a-z0-9_]+|[\u4e00-\u9fff]/g) || [],
          },
          searchOptions: { combineWith: 'AND' },
        },
        translations: {
          button: { buttonText: '搜索文档', buttonAriaLabel: '搜索文档' },
          modal: {
            noResultsText: '没有找到相关内容',
            resetButtonTitle: '清空搜索',
            displayDetails: '显示详情',
            footer: { selectText: '选择', navigateText: '切换', closeText: '关闭' },
          },
        },
      },
    },
    outline: { label: '本页目录', level: [2, 3] },
    docFooter: { prev: '上一章', next: '下一章' },
    editLink: { pattern: repo + '/edit/main/docs/:path', text: '在 GitHub 上编辑此页' },
    lastUpdated: { text: '最近更新' },
    sidebarMenuLabel: '章节',
    returnToTopLabel: '返回顶部',
    darkModeSwitchLabel: '外观',
    footer: { message: 'fan-api · Go / PostgreSQL / React' },
  },
  markdown: {
    lineNumbers: true,
    config(md) {
      // Keep relative source links usable both in GitHub Markdown and on Pages.
      const link = md.renderer.rules.link_open!
      md.renderer.rules.link_open = (tokens, idx, options, env, self) => {
        const href = tokens[idx].attrGet('href')
        if (href?.startsWith('../'))
          tokens[idx].attrSet('href', repo + '/blob/main/' + href.slice(3))
        return link(tokens, idx, options, env, self)
      }
      const fence = md.renderer.rules.fence!
      md.renderer.rules.fence = (tokens, idx, options, env, self) => {
        const token = tokens[idx]
        if (token.info.trim() !== 'mermaid') return fence(tokens, idx, options, env, self)
        const svg = renderMermaidSVG(token.content, {
          bg: '#f4f8ff',
          fg: '#162f52',
          accent: '#1656c5',
          font: 'sans-serif',
        })
        const img = 'data:image/svg+xml;base64,' + Buffer.from(svg).toString('base64')
        const alt = token.content.includes('sequenceDiagram')
          ? '请求准入和计费时序图'
          : '网关系统架构图'
        return '<div class="diagram"><img src="' + img + '" alt="' + alt + '"></div>'
      }
    },
  },
})
