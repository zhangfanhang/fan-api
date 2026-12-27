---
layout: home
title: 模型网关学习手册
hero:
  name: fan-api
  text: 从一条请求读懂 Go 网关
  tagline: 从 React 发出第一条消息，跟着 Go 代码看模型如何路由，再用 PostgreSQL 核对每一笔费用。
  image:
    src: /coast.svg
    alt: fan-api 双帆船
  actions:
    - theme: brand
      text: 启动本地演示
      link: /setup
    - theme: alt
      text: 阅读源码导读
      link: /learning
features:
  - title: 01　发送第一条消息
    details: 创建一把调用密钥，向 demo 发送 Hi。无需厂商账号，用回显结果验证接口和限流。
    link: /console
    linkText: 跟着控制台操作
  - title: 02　接入真实模型
    details: 对照请求与响应 JSON，配置上游地址和模型别名，用熟悉的 Axios 调用网关。
    link: /api
    linkText: 查看 API 参考
  - title: 03　核对每一笔费用
    details: 搞懂额度预留、行锁和事务回滚，动手用 SQL 验证总账与调用明细是否一致。
    link: /billing
    linkText: 查看计费流程
---
