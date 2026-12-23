export default function AboutView({ total, running, pinned }) {
  return (
    <section className="about-panel">
      <div className="about-hero">
        <div>
          <h1>关于 ServiceDeck</h1>
          <p className="toolbar-subtitle">本地服务台：统一管理中间件、数据库、容器与系统服务</p>
        </div>
      </div>
      <div className="about-grid">
        <div className="about-card"><strong>{total}</strong><span>已录入服务</span></div>
        <div className="about-card"><strong>{running}</strong><span>运行中服务</span></div>
        <div className="about-card"><strong>{pinned}</strong><span>置顶服务</span></div>
      </div>
      <div className="about-copy">
        <p className="toolbar-subtitle">Copyright © 2026 soyocan</p>
        <p className="toolbar-subtitle">PolyForm Noncommercial License 1.0.0 · 仅限非商业用途</p>
      </div>
    </section>
  );
}
