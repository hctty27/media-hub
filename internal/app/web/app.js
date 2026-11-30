(() => {
  const app = document.getElementById("app");
  const lightbox = document.getElementById("lightbox");
  const state = { page: "home", query: "", category: "", sort: "new", categories: [], admin: false, syncTimer: null, offset: 0, adminOffset: 0, adminQuery: "" };
  const $ = (selector, root = document) => root.querySelector(selector);
  const esc = (value = "") => String(value).replace(/[&<>"']/g, c => ({ "&":"&amp;","<":"&lt;",">":"&gt;",'"':"&quot;","'":"&#39;" }[c]));
  const fmt = value => {
    const n = Number(value || 0);
    return n >= 10000 ? (n / 10000).toFixed(1) + "万" : n.toLocaleString("zh-CN");
  };
  const fmtSize = value => {
    const n = Number(value || 0);
    if (!n) return "大小未知";
    if (n >= 1024 ** 3) return (n / 1024 ** 3).toFixed(2) + " GB";
    if (n >= 1024 ** 2) return (n / 1024 ** 2).toFixed(1) + " MB";
    return (n / 1024).toFixed(0) + " KB";
  };
  const api = async (path, options = {}) => {
    const response = await fetch(path, {
      credentials: "same-origin",
      headers: { "Content-Type": "application/json", ...(options.headers || {}) },
      ...options
    });
    const contentType = response.headers.get("content-type") || "";
    const data = contentType.includes("application/json") ? await response.json() : await response.text();
    if (!response.ok) throw new Error(data?.error || `请求失败 (${response.status})`);
    return data;
  };
  const assetKind = item => item.video_count > 0 && item.image_count > 0 ? "图文视频" : item.video_count > 0 ? "视频合集" : "图片合集";
  const cover = item => item.cover_url
    ? `<img loading="lazy" decoding="async" src="${esc(item.cover_url)}" alt="${esc(item.title)}">`
    : `<div class="cover-placeholder">✳</div>`;
  const card = item => `
    <article class="resource-card" data-open="${esc(item.slug)}">
      <div class="cover">${cover(item)}<span class="kind-tag">${assetKind(item)}</span><span class="cover-count">${item.asset_count || 0} 个文件</span></div>
      <div class="card-body">
        <div class="card-title">${esc(item.title)}</div>
        <div class="card-description">${esc(item.description || "暂无描述")}</div>
        <div class="card-meta"><span>${esc(item.category)}</span><span>${fmt(item.views)} 浏览</span></div>
      </div>
    </article>`;
  const shell = (content, active = "") => `
    <div class="site-shell">
      <header class="topbar">
        <a class="brand" href="/" data-route="/">
          <span class="brand-mark">F</span><span><span class="brand-name">FRAME</span><span class="brand-sub">MEDIA COLLECTION</span></span>
        </a>
        <nav class="main-nav">
          <a href="/" data-route="/" class="${active === "home" ? "active" : ""}">发现</a>
          <a href="/videos" data-route="/videos" class="${active === "videos" ? "active" : ""}">视频</a>
          <a href="/photos" data-route="/photos" class="${active === "photos" ? "active" : ""}">图片</a>
        </nav>
        <label class="header-search"><span class="search-icon">⌕</span><input id="global-search" type="search" placeholder="搜索资源、分类或标签…" value="${esc(state.query)}"></label>
        <a class="admin-link" href="/admin" data-route="/admin">管理后台 ↗</a>
        <button class="mobile-menu" id="mobile-menu" aria-label="菜单">☰</button>
      </header>
      ${content}
      <footer class="container site-footer"><span>FRAME · A PLACE FOR VISUAL DISCOVERY</span><span>仅展示管理员明确发布的公开资源</span></footer>
    </div>`;
  const sectionHead = (title, sub, link = "") => `
    <div class="section-head"><div><div class="section-title">${title}</div><div class="section-sub">${sub}</div></div>
    ${link ? `<a class="text-link" href="${link}" data-route="${link}">查看全部 →</a>` : ""}</div>`;
  const getCategories = async () => {
    try { state.categories = (await api("/api/public/categories")).items || []; } catch (_) { state.categories = []; }
  };
  const loadResources = async (params = {}) => {
    const q = new URLSearchParams();
    if (params.category) q.set("category", params.category);
    if (params.q) q.set("q", params.q);
    if (params.sort) q.set("sort", params.sort);
    q.set("limit", String(params.limit || 24));
    q.set("offset", String(params.offset || 0));
    if (params.kind) q.set("kind", params.kind);
    return api("/api/public/resources?" + q.toString());
  };
  const pager = (result, id) => {
    const offset = result.offset || 0, limit = result.limit || 24, total = result.total || 0;
    return `<div class="button-row" style="justify-content:center;margin:20px 0"><button class="btn" data-page="${id}" data-offset="${Math.max(0,offset-limit)}" ${offset===0?"disabled":""}>上一页</button><span class="muted">${total ? offset+1 : 0}–${Math.min(offset+limit,total)} / ${total}</span><button class="btn" data-page="${id}" data-offset="${offset+limit}" ${offset+limit>=total?"disabled":""}>下一页</button></div>`;
  };
  const bindPager = (id, callback) => document.querySelectorAll('[data-page="'+id+'"]').forEach(btn => btn.addEventListener("click", () => callback(Number(btn.dataset.offset))));
  const renderHome = async () => {
    state.page = "home";
    const result = await loadResources({ q: state.query, sort: "new", limit: 24 });
    const items = result.items || [];
    const featured = items.filter(x => x.featured);
    const hero = featured[0] || items[0];
    const latest = items.slice(0, 8);
    const picks = (featured.length ? featured : items).slice(0, 4);
    const categories = state.categories.slice(0, 8);
    app.innerHTML = shell(`
      <main class="container">
        <section class="hero">
          ${hero?.cover_url ? `<img class="hero-image" fetchpriority="high" decoding="async" src="${esc(hero.cover_url)}" alt="">` : ""}
          <div class="hero-content">
            <div class="eyebrow">A WORLD OF VISUAL STORIES</div>
            <h1>发现值得收藏的<br>每一个瞬间。</h1>
            <p>精选视频、摄影作品与视觉合集。所有内容来自经过筛选的媒体档案，在这里发现更多值得观看和收藏的内容。</p>
            <div class="button-row"><a class="btn btn-primary" href="/videos" data-route="/videos">探索视频 →</a><a class="btn" href="/photos" data-route="/photos">浏览图片</a></div>
          </div>
        </section>
        <section class="stats">
          <div class="stat"><strong>${result.total || items.length}</strong><span>公开资源</span></div>
          <div class="stat"><strong>${items.reduce((n,x)=>n+(x.video_count>0?1:0),0)}</strong><span>含视频资源</span></div>
          <div class="stat"><strong>${items.reduce((n,x)=>n+(x.image_count>0?1:0),0)}</strong><span>含图片资源</span></div>
          <div class="stat"><strong>${items.reduce((n,x)=>n+(x.asset_count||0),0)}</strong><span>本页媒体文件</span></div>
        </section>
        ${categories.length ? `<section class="section">${sectionHead("探索分类","EXPLORE CATEGORIES")}<div class="category-row">${categories.map(c=>`<button class="chip" data-category="${esc(c)}">${esc(c)}</button>`).join("")}</div></section>` : ""}
        <section class="section">${sectionHead("编辑精选","EDITOR'S PICKS","/videos")}<div class="resource-grid">${picks.length ? picks.map(card).join("") : `<div class="empty">暂时还没有公开资源。管理员完成云盘同步并发布后，内容会显示在这里。</div>`}</div></section>
        <section class="section">${sectionHead("最近更新","LATEST UPDATES","/photos")}<div class="resource-grid">${latest.map(card).join("") || `<div class="empty">暂无公开资源</div>`}</div></section>
      </main>`, "home");
    bindCommon();
  };
  const renderBrowse = async type => {
    state.page = type;
    const result = await loadResources({ q: state.query, category: state.category, sort: state.sort, kind: type === "videos" ? "video" : "image", offset: state.offset });
    const items = (result.items || []).filter(x => type === "videos" ? x.video_count > 0 : x.image_count > 0);
    app.innerHTML = shell(`
      <main class="container">
        <div class="page-heading"><div class="eyebrow">${type === "videos" ? "WATCH & DISCOVER" : "VISUAL GALLERY"}</div><h1>${type === "videos" ? "视频资源" : "图片资源"}</h1><p>${type === "videos" ? "从短片到长视频，发现值得观看的内容。" : "用视觉探索世界，浏览摄影与图片合集。"}</p></div>
        <div class="toolbar">
          <div class="category-row" style="margin:0">${["全部", ...state.categories].map(c=>`<button class="chip ${(state.category === c || (!state.category && c === "全部")) ? "active" : ""}" data-category="${c === "全部" ? "" : esc(c)}">${esc(c)}</button>`).join("")}</div>
          <select class="select" id="sort-select"><option value="new">最新发布</option><option value="popular">最多浏览</option><option value="oldest">最早发布</option><option value="title">标题排序</option></select>
        </div>
        <div class="section-head"><span class="result-count">${result.total || 0} 条资源</span></div>
        <div class="resource-grid">${items.map(card).join("") || `<div class="empty">没有找到匹配的资源</div>`}</div>${pager(result,"browse")}
      </main>`, type);
    bindPager("browse", n=>{state.offset=n;renderBrowse(type);});
    $("#sort-select").value = state.sort;
    bindCommon();
    $("#sort-select")?.addEventListener("change", e => { state.sort = e.target.value; state.offset=0; renderBrowse(type); });
  };
  const renderSearch = async () => {
    state.page = "search";
    const result = await loadResources({ q: state.query, sort: state.sort, offset:state.offset });
    const items = result.items || [];
    app.innerHTML = shell(`
      <main class="container">
        <div class="page-heading"><div class="eyebrow">SEARCH RESULTS</div><h1>搜索结果</h1><p>“${esc(state.query)}” 找到 ${result.total || items.length} 条相关资源。</p></div>
        <div class="resource-grid" style="margin-top:22px">${items.map(card).join("") || `<div class="empty">没有找到相关资源，试试其他关键词。</div>`}</div>${pager(result,"search")}
      </main>`);
    bindCommon();
    bindPager("search", n=>{state.offset=n;renderSearch();});
  };
  const renderDetail = async slug => {
    state.page = "detail";
    let item;
    try { item = await api("/api/public/resources/" + encodeURIComponent(slug)); }
    catch (error) { app.innerHTML = shell(`<main class="container"><div class="empty" style="margin:60px 0">${esc(error.message)}</div></main>`); bindCommon(); return; }
    const videos = item.assets.filter(x => x.mime_type.startsWith("video/"));
    const images = item.assets.filter(x => x.mime_type.startsWith("image/"));
    const renderAssets = assets => assets.map(asset => {
      if (asset.mime_type.startsWith("video/")) {
        return `<article class="media-item"><video controls preload="none" playsinline loading="lazy" ${asset.thumbnail_url ? `poster="${esc(asset.thumbnail_url)}"` : ""}><source src="${esc(asset.content_url)}" type="${esc(asset.mime_type)}"></video><div class="media-caption">${esc(asset.name)} · ${fmtSize(asset.size_bytes)}</div></article>`;
      }
      if (asset.mime_type.startsWith("image/")) {
        const thumb = asset.thumbnail_url || asset.content_url;
        return `<article class="media-item"><img loading="lazy" decoding="async" src="${esc(thumb)}" data-full="${esc(asset.content_url)}" data-caption="${esc(asset.name)}" alt="${esc(asset.name)}"><div class="media-caption">${esc(asset.name)} · ${fmtSize(asset.size_bytes)}</div></article>`;
      }
      return "";
    }).join("");
    app.innerHTML = shell(`
      <main class="container">
        <button class="detail-back" id="back-button">← 返回资源列表</button>
        <div class="detail-layout">
          <div>
            <div class="detail-cover">${item.cover_url ? `<img decoding="async" fetchpriority="high" src="${esc(item.cover_url)}" alt="${esc(item.title)}">` : `<div class="cover-placeholder" style="height:250px">✳</div>`}</div>
            <section class="section">
              ${sectionHead("资源内容", `${item.assets.length} FILES · ${videos.length} VIDEOS · ${images.length} IMAGES`)}
              <div class="media-grid" id="detail-media">${renderAssets(item.assets.slice(0,24)) || `<div class="empty">该资源暂时没有可展示的媒体文件</div>`}</div>${item.assets.length>24?`<button class="btn" id="more-media">加载更多</button>`:""}
            </section>
          </div>
          <aside class="detail-info">
            <div class="eyebrow">${esc(item.category).toUpperCase()} / COLLECTION</div>
            <h1>${esc(item.title)}</h1><p>${esc(item.description || "暂无描述")}</p>
            <div class="detail-label">资源类型</div><div class="detail-value">${assetKind(item)}</div>
            <div class="detail-label">内容数量</div><div class="detail-value">${item.assets.length} 个文件（${videos.length} 个视频，${images.length} 张图片）</div>
            <div class="detail-label">浏览量</div><div class="detail-value">${fmt(item.views)}</div>
            <div class="detail-label">分类</div><div class="tag-list"><span class="tag">${esc(item.category)}</span></div>
          </aside>
        </div>
      </main>`);
    bindCommon();
    $("#back-button")?.addEventListener("click", () => history.length > 1 ? history.back() : navigate("/"));
    let shown=24;
    $("#detail-media").addEventListener("click", e=>{const img=e.target.closest("[data-full]");if(img)openLightbox(img.dataset.full,img.dataset.caption);});
    $("#more-media")?.addEventListener("click",e=>{ $("#detail-media").insertAdjacentHTML("beforeend",renderAssets(item.assets.slice(shown,shown+24)));shown+=24;if(shown>=item.assets.length)e.target.remove();});
  };
  const renderLogin = () => {
    state.page = "admin";
    app.innerHTML = shell(`<main class="container"><section class="login-card"><div class="brand-mark">F</div><div class="eyebrow" style="margin-top:17px">PRIVATE ADMIN AREA</div><h1>管理后台</h1><p>登录后可以连接 Google Drive、同步资源并控制哪些内容对公众开放。</p><form id="login-form"><input id="admin-password" type="password" autocomplete="current-password" placeholder="管理员密码" required><button class="btn btn-primary" style="width:100%">登录管理后台</button></form><div id="login-message"></div></section></main>`);
    bindCommon();
    $("#login-form").addEventListener("submit", async e => {
      e.preventDefault();
      const button = $("button", e.currentTarget);
      button.disabled = true; button.textContent = "正在登录…";
      try { await api("/api/admin/login", { method: "POST", body: JSON.stringify({ password: $("#admin-password").value }) }); renderAdmin(); }
      catch (error) { $("#login-message").innerHTML = `<div class="notice error">${esc(error.message)}</div>`; button.disabled = false; button.textContent = "登录管理后台"; }
    });
  };
  const renderAdmin = async () => {
    state.page = "admin";
    try { await api("/api/admin/me"); }
    catch (_) { renderLogin(); return; }
    const [drive, resources, sync, perf] = await Promise.all([
      api("/api/admin/drive/status"), api("/api/admin/resources?"+new URLSearchParams({limit:30,offset:state.adminOffset,q:state.adminQuery})), api("/api/admin/sync/status"), api("/api/admin/performance").catch(()=>({}))
    ]);
    const items = resources.items || [];
    app.innerHTML = shell(`
      <main class="admin-wrap">
        <div class="admin-heading"><div><div class="eyebrow">CONTROL CENTER</div><h1>资源管理</h1><div class="muted" style="font-size:11px">管理公开展示内容与 Google Drive 数据源</div></div><button class="btn" id="logout-button">退出登录</button></div>
        <section class="admin-card">
          <h2>Google Drive 数据源</h2>
          <div class="admin-row"><span class="muted" style="font-size:11px">连接状态：</span><strong>${drive.connected ? "已连接" : "未连接"}</strong><a class="btn btn-primary" href="/api/admin/drive/connect">${drive.connected ? "重新授权" : "连接 Google Drive"}</a>${drive.connected ? `<button class="btn btn-danger" id="disconnect-drive">断开连接</button>` : ""}</div>
          <div class="admin-status">${drive.configured ? "OAuth 客户端已配置。" : "尚未配置 GOOGLE_CLIENT_ID / GOOGLE_CLIENT_SECRET / GOOGLE_REDIRECT_URL。" } 云盘授权只保存在服务端。</div>
          <div class="admin-row" style="margin-top:13px"><input id="root-folder" placeholder="Google Drive 根文件夹 ID" value="${esc(drive.root_folder_id || "")}"><button class="btn" id="save-root">保存文件夹</button><button class="btn btn-primary" id="sync-button" ${!drive.connected ? "disabled" : ""}>开始同步</button></div>
          <div class="admin-status" id="sync-status">${sync.running ? "正在同步…" : sync.last_error ? "上次同步失败：" + esc(sync.last_error) : sync.finished_at ? `上次同步完成：${sync.resources} 个资源，${sync.assets} 个媒体文件` : "同步会扫描根目录下的子文件夹；每个子文件夹会成为一个资源，文件夹内图片和视频会归为一组。新发现的资源默认不公开。"}</div>
        </section>
        <section class="admin-card"><h2>传输性能（进程启动后）</h2><div class="admin-status">回源平均响应头延迟 ${fmt(perf.average_upstream_ms)} ms · 回源 ${fmt(perf.upstream_requests)} 次 · OAuth 刷新 ${fmt(perf.token_refreshes)} 次 · 缩略图命中 ${fmt(perf.cache_hits)} / 未命中 ${fmt(perf.cache_misses)} · 缓存 ${fmtSize(perf.cache_bytes)} · 活跃原文件请求 ${fmt(perf.active)} · 已传输 ${fmtSize(perf.bytes)} · 错误 ${fmt(perf.errors)} · 429 ${fmt(perf.rate_limits)}</div></section>
        <section class="admin-card">
          <div class="section-head"><div><h2 style="margin:0">资源目录</h2><div class="section-sub">${resources.total || 0} ITEMS · 仅发布内容对公众可见</div></div><form id="admin-search" class="button-row"><input id="admin-filter" class="field" style="max-width:220px" placeholder="筛选资源…" value="${esc(state.adminQuery)}"><button class="btn">搜索</button></form></div>
          <div class="admin-list" id="admin-list">${items.map(adminResource).join("") || `<div class="empty">暂无匹配资源。</div>`}</div>${pager(resources,"admin")}
        </section>
      </main>`);
    bindCommon();
    $("#logout-button").addEventListener("click", async () => { await api("/api/admin/logout", { method: "POST", body: "{}" }); renderLogin(); });
    $("#save-root").addEventListener("click", async () => {
      try { await api("/api/admin/settings/root-folder", { method: "POST", body: JSON.stringify({ folder_id: $("#root-folder").value }) }); notice("根文件夹 ID 已保存。"); }
      catch (error) { notice(error.message, true); }
    });
    $("#sync-button").addEventListener("click", async () => {
      try { await api("/api/admin/sync", { method: "POST", body: "{}" }); notice("同步任务已启动。"); watchSync(); }
      catch (error) { notice(error.message, true); }
    });
    $("#disconnect-drive")?.addEventListener("click", async () => {
      if (!confirm("断开 Google Drive 授权？已同步的目录记录不会删除。")) return;
      await api("/api/admin/drive/disconnect", { method: "POST", body: "{}" }); renderAdmin();
    });
    bindPager("admin",n=>{state.adminOffset=n;renderAdmin();});
    $("#admin-search").addEventListener("submit", e => {e.preventDefault();state.adminQuery=$("#admin-filter").value.trim();state.adminOffset=0;renderAdmin();});
    document.querySelectorAll("[data-save-resource]").forEach(form => form.addEventListener("submit", async e => {
      e.preventDefault();
      const id = form.dataset.saveResource;
      const payload = {
        title: $("[name=title]", form).value,
        description: $("[name=description]", form).value,
        category: $("[name=category]", form).value,
        published: $("[name=published]", form).checked,
        featured: $("[name=featured]", form).checked
      };
      try { await api("/api/admin/resources/" + id, { method: "PATCH", body: JSON.stringify(payload) }); notice("资源设置已保存。"); renderAdmin(); }
      catch (error) { notice(error.message, true); }
    }));
    if (sync.running) watchSync();
  };
  const adminResource = item => `
    <article class="admin-resource" data-search="${esc((item.title+" "+item.category).toLowerCase())}">
      <div class="admin-resource-top">
        ${item.cover_url ? `<img class="admin-thumb" loading="lazy" decoding="async" src="${esc(item.cover_url)}" alt="">` : `<div class="admin-thumb"></div>`}
        <div><div class="admin-resource-title">${esc(item.title)}</div><div class="admin-resource-meta">${esc(item.category)} · ${item.asset_count} 文件 · ${item.image_count} 图片 · ${item.video_count} 视频 · ${fmt(item.views)} 浏览</div></div>
        <div class="admin-actions"><span class="tag">${item.published ? "已公开" : "未公开"}</span><a class="btn" href="/resources/${encodeURIComponent(item.slug)}" target="_blank" rel="noopener">预览 ↗</a></div>
      </div>
      <details style="margin-top:11px"><summary class="muted" style="font-size:10px;cursor:pointer">编辑展示信息</summary>
        <form class="admin-edit" data-save-resource="${esc(item.id)}">
          <input class="field" name="title" maxlength="180" value="${esc(item.title)}" placeholder="资源标题" required>
          <input class="field" name="category" maxlength="48" value="${esc(item.category)}" placeholder="分类" required>
          <textarea name="description" maxlength="3000" placeholder="资源描述">${esc(item.description)}</textarea>
          <label class="checkline"><input type="checkbox" name="published" ${item.published ? "checked" : ""}> 发布到公开网站</label>
          <label class="checkline"><input type="checkbox" name="featured" ${item.featured ? "checked" : ""}> 首页精选</label>
          <button class="btn btn-primary" type="submit">保存修改</button>
        </form>
      </details>
    </article>`;
  const notice = (message, error = false) => {
    let node = $("#admin-notice");
    if (!node) { node = document.createElement("div"); node.id = "admin-notice"; node.className = "notice"; $(".admin-wrap").prepend(node); }
    node.className = "notice" + (error ? " error" : "");
    node.textContent = message;
  };
  const watchSync = () => {
    if (state.syncTimer) clearInterval(state.syncTimer);
    state.syncTimer = setInterval(async () => {
      if (state.page !== "admin") { clearInterval(state.syncTimer); return; }
      try {
        const sync = await api("/api/admin/sync/status");
        const status = $("#sync-status");
        if (status) status.textContent = sync.running ? "正在同步 Google Drive…" : sync.last_error ? "同步失败：" + sync.last_error : sync.finished_at ? `同步完成：扫描 ${sync.resources} 个资源，处理 ${sync.assets} 个媒体文件` : "等待首次同步";
        if (!sync.running && sync.finished_at) { clearInterval(state.syncTimer); renderAdmin(); }
      } catch (_) { clearInterval(state.syncTimer); }
    }, 2500);
  };
  const openLightbox = (src, caption) => {
    $(".lightbox-content", lightbox).innerHTML = `<img src="${esc(src)}" alt="">`;
    $(".lightbox-caption", lightbox).textContent = caption || "";
    lightbox.classList.remove("hidden");
    lightbox.setAttribute("aria-hidden", "false");
  };
  const closeLightbox = () => { lightbox.classList.add("hidden"); lightbox.setAttribute("aria-hidden", "true"); $(".lightbox-content", lightbox).innerHTML = ""; };
  const navigate = path => { history.pushState({}, "", path); state.query = ""; state.category = ""; state.sort = "new"; state.offset=0; renderRoute(); };
  const bindCommon = () => {
    document.querySelectorAll(".cover img").forEach(img => img.addEventListener("error", () => img.remove(), { once: true }));
    document.querySelectorAll("[data-route]").forEach(link => link.addEventListener("click", e => { e.preventDefault(); navigate(link.dataset.route); }));
    document.querySelectorAll("[data-open]").forEach(el => el.addEventListener("click", () => navigate("/resources/" + encodeURIComponent(el.dataset.open))));
    document.querySelectorAll("[data-category]").forEach(button => button.addEventListener("click", () => { state.category = button.dataset.category || ""; state.offset=0; renderBrowse(state.page === "videos" ? "videos" : "photos"); }));
    const search = $("#global-search");
    search?.addEventListener("keydown", e => {
      if (e.key === "Enter") {
        state.query = search.value.trim(); state.offset=0;
        state.category = "";
        history.pushState({}, "", "/search?q=" + encodeURIComponent(state.query));
        renderSearch();
      }
    });
    $("#mobile-menu")?.addEventListener("click", () => {
      const links = ["/", "/videos", "/photos", "/admin"];
      const choice = prompt("输入页面：1 发现 / 2 视频 / 3 图片 / 4 管理后台");
      const path = links[Number(choice) - 1];
      if (path) navigate(path);
    });
  };
  const renderRoute = async () => {
    if (state.syncTimer) { clearInterval(state.syncTimer); state.syncTimer = null; }
    const path = decodeURIComponent(location.pathname);
    if (path !== "/admin" && path !== "/admin/" && !path.startsWith("/resources/")) await getCategories();
    if (path === "/admin" || path === "/admin/") return renderAdmin();
    if (path === "/videos") return renderBrowse("videos");
    if (path === "/photos") return renderBrowse("photos");
    if (path === "/search") { state.query = new URLSearchParams(location.search).get("q") || ""; return renderSearch(); }
    if (path.startsWith("/resources/")) return renderDetail(path.slice("/resources/".length));
    return renderHome();
  };
  lightbox.addEventListener("click", e => { if (e.target === lightbox || e.target.closest(".lightbox-close")) closeLightbox(); });
  document.addEventListener("keydown", e => { if (e.key === "Escape") closeLightbox(); });
  window.addEventListener("popstate", renderRoute);
  renderRoute().catch(error => { app.innerHTML = `<main class="container"><div class="empty" style="margin:60px 0">页面加载失败：${esc(error.message)}</div></main>`; });
})();
