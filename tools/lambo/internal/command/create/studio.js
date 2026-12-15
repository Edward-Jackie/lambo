'use strict';

const byId = (id) => document.getElementById(id);
const token = location.hash.slice(1);
const types = { string: '文本', number: '数值', boolean: '布尔' };
const flags = { true: '是', false: '否' };
const widgets = {
  '': '自动', input: '单行文本', textarea: '多行文本', number: '数字输入',
  select: '下拉选择', radio: '单选', checkbox: '复选', tree: '树形选择',
  date: '日期', datetime: '日期时间', image: '图片上传', file: '文件上传', editor: '富文本',
};
const operators = {
  off: '不查询', '': '自动匹配', eq: '等于', ne: '不等于', like: '包含',
  gt: '大于', gte: '大于等于', lt: '小于', lte: '小于等于', between: '日期区间',
};

const nameField = () => ({ name: 'name', label: '名称', type: 'string', required: true, search: true, maxLength: 128 });
const scope = () => ({ ownerField: 'created_by', deptField: 'dept_id' });
let modules = [{
  name: 'material', title: '物料管理', dataScope: scope(),
  fields: [nameField(), { name: 'stock', label: '库存', type: 'number', search: true, queryType: 'gt' },
    { name: 'receivedOn', label: '入库日期', type: 'string', widget: 'date', search: true, queryType: 'between' }],
}];
let current = 0;
let expanded;
const active = () => modules[current];

function element(tag, attrs, ...children) {
  const node = Object.assign(document.createElement(tag), attrs);
  node.append(...children);
  return node;
}

function button(label, handler, disabled = false, extra = '') {
  return element('button', { type: 'button', className: 'plain ' + extra, onclick: handler, disabled }, label);
}

function text(label, item, key, placeholder = '', numeric = false, onEdit) {
  const input = element('input', { type: numeric ? 'number' : 'text', value: item[key] ?? '', placeholder });
  if (numeric) input.step = key === 'maxLength' ? '1' : 'any';
  if (key === 'maxLength') input.min = '1';
  input.oninput = () => {
    if (input.value === '') delete item[key];
    else item[key] = numeric ? input.valueAsNumber : input.value;
    onEdit?.();
  };
  return element('label', {}, label, input);
}

function select(label, choices, value, action) {
  const input = element('select', {});
  input.setAttribute('aria-label', label);
  for (const [key, title] of Object.entries(choices)) input.add(new Option(title, key));
  if (value != null && !Object.hasOwn(choices, value)) input.add(new Option('不适用 · ' + value, value));
  input.value = value ?? '';
  input.onchange = () => action(input.value);
  return element('label', {}, label, input);
}

function flag(label, checked, change) {
  const input = element('input', { type: 'checkbox', checked: !!checked });
  input.onchange = () => change(input.checked);
  return element('label', { className: 'flag' }, input, label);
}

function typedInput(label, field, item, key, placeholder) {
  if (field.type === 'boolean') {
    return select(label, { '': '未设置', ...flags }, item[key], (v) => {
      if (v === '') delete item[key];
      else item[key] = v === 'true';
    });
  }
  return text(label, item, key, placeholder, field.type === 'number');
}

function drawNav() {
  byId('count').textContent = modules.length;
  byId('remove').disabled = modules.length === 1;
  const nav = byId('modules');
  nav.replaceChildren();
  modules.forEach((m, i) => {
    const entry = button(m.title || m.name || '未命名模块', () => showModule(i));
    entry.className = '';
    entry.setAttribute('aria-current', String(current === i));
    entry.append(element('code', {}, m.name || '填写模块名'));
    nav.append(entry);
  });
}

function showModule(index) {
  current = index;
  expanded = null;
  const m = active();
  drawNav();
  const api = text('接口路径', m, 'api');
  const permission = text('权限前缀', m, 'permission');
  const parent = text('侧栏父目录路由名', m, 'parentRouteName');
  const defaults = () => {
    api.lastChild.placeholder = '/api/' + (m.name || '模块名');
    permission.lastChild.placeholder = 'business:' + (m.name || '模块名');
    parent.lastChild.placeholder = m.domain === 'system' ? 'SystemTools' : 'BusinessWorkspace';
    drawNav();
  };
  defaults();
  byId('module').replaceChildren(
    text('模块名', m, 'name', '如 product-item', false, defaults),
    text('页面标题', m, 'title', '默认使用模块名', false, drawNav),
    select('后端模块', { business: '业务', system: '系统' }, m.domain ?? 'business', (v) => { m.domain = v; defaults(); }),
    select('主键类型', { number: '数字', string: '字符串' }, m.idType ?? 'number', (v) => { m.idType = v; }),
    api, permission, parent,
    flag('按本人及部门控制数据', m.dataScope, (checked) => {
      if (checked) m.dataScope = scope();
      else delete m.dataScope;
    }),
  );
  drawFields();
}

function availableWidgets(field) {
  const names = ['', 'select', 'radio'];
  if (field.type === 'string') names.push('input', 'textarea', 'checkbox', 'tree', 'date', 'datetime', 'image', 'file', 'editor');
  if (field.type === 'number') names.push('number', 'tree');
  return Object.fromEntries(names.map((key) => [key, widgets[key]]));
}

function availableOperators(field) {
  const names = ['off'];
  if (!field.sensitive) {
    names.push('', 'eq', 'ne');
    const date = ['date', 'datetime'].includes(field.widget);
    if (date || field.type === 'number') names.push('gt', 'gte', 'lt', 'lte');
    if (date) names.push('between');
    if (field.type === 'string' && !field.options?.length && ['', 'input', 'textarea', 'editor'].includes(field.widget || '')) {
      names.push('like');
    }
  }
  return Object.fromEntries(names.map((key) => [key, operators[key]]));
}

function manageOptions(field, panel) {
  const tree = field.widget === 'tree';
  const options = field.options || [];
  panel.append(element('div', { className: 'row' }, '选项', button('＋ 添加选项', () => {
    if (!field.options) field.options = [];
    field.options.push({ label: '' });
    if (field.queryType === 'like') delete field.queryType;
    drawFields();
  })));
  if (tree) panel.append(element('small', {}, '上级值填写其他节点的存储值，根节点留空。'));
  if (field.widget === 'checkbox') panel.append(element('small', {}, '多个默认值用英文逗号分隔，单个选项值不可包含逗号。'));
  if (!options.length) {
    panel.append(element('small', {}, field.type === 'boolean' ? '留空将使用「是 / 否」。' : '自定义选择控件需至少一个选项。'));
  }
  options.forEach((o, i) => {
    const row = element('div', { className: 'option' },
      text('显示名称', o, 'label'), typedInput('存储值', field, o, 'value'));
    if (tree) row.append(typedInput('上级值', field, o, 'parent'));
    row.append(
      flag('停用', o.disabled, (checked) => { o.disabled = checked; }),
      button('移除选项', () => { options.splice(i, 1); drawFields(); }, false, 'danger'),
    );
    panel.append(row);
  });
}

function fieldSettings(f) {
  const extras = element('div', { className: 'extras' });
  const grid = element('div', { className: 'grid' },
    typedInput('默认值', f, f, 'default', { date: 'YYYY-MM-DD', datetime: 'YYYY-MM-DD HH:mm:ss' }[f.widget]),
    text('说明', f, 'description', '字段来源或修改条件'),
  );
  if (f.type === 'string') grid.append(text('最大长度', f, 'maxLength', '留空不限制', true));
  grid.append(element('div', { className: 'switches' },
    flag('只读', f.readOnly, (checked) => { f.readOnly = checked; }),
    flag('敏感（禁用筛选、导出）', f.sensitive, (checked) => {
      f.sensitive = checked;
      if (checked) { f.search = false; delete f.queryType; }
      drawFields();
    }),
  ));
  extras.append(grid);
  if (['', 'radio', 'checkbox', 'select', 'tree'].includes(f.widget || '')) manageOptions(f, extras);
  return extras;
}

function drawFields() {
  const fields = active().fields;
  byId('summary').textContent = fields.length + ' 个字段 · ' + fields.filter((f) => f.search).length + ' 个查询条件';
  const table = byId('fields');
  table.replaceChildren();
  fields.forEach((f, i) => {
    function move(offset) {
      fields.splice(i, 1);
      fields.splice(i + offset, 0, f);
      drawFields();
    }
    const row = element('div', { className: 'field' },
      text('字段名', f, 'name', '如 productName'),
      text('字段标签', f, 'label', '如 商品名称'),
      select('存储类型', types, f.type, (v) => {
        if ((f.options?.length || f.default != null) && !confirm('切换类型会清空默认值和选项，继续吗？')) return drawFields();
        f.type = v;
        delete f.options; delete f.default; delete f.widget; delete f.queryType;
        if (v !== 'string') delete f.maxLength;
        drawFields();
      }),
      select('表单控件', availableWidgets(f), f.widget, (v) => {
        if (!['', 'tree', 'checkbox', 'radio', 'select'].includes(v) && f.options?.length) {
          if (!confirm('这个控件不支持选项，确定清空选项吗？')) return drawFields();
          delete f.options;
        }
        if (v !== 'tree') f.options?.forEach((o) => delete o.parent);
        f.widget = v;
        if (!Object.hasOwn(availableOperators(f), f.queryType)) delete f.queryType;
        if (['tree', 'checkbox', 'radio', 'select'].includes(v)) expanded = f;
        drawFields();
      }),
      select('查询方式', availableOperators(f), f.search ? f.queryType : 'off', (v) => {
        f.search = v !== 'off';
        if (v && f.search) f.queryType = v;
        else delete f.queryType;
        drawFields();
      }),
      element('div', { className: 'actions tight' },
        flag('必填', f.required, (checked) => { f.required = checked; }),
        button(expanded === f ? '收起' : '设置', () => { expanded = expanded === f ? null : f; drawFields(); }),
        button('上移', () => move(-1), i === 0),
        button('下移', () => move(1), i === fields.length - 1),
        button('删除', () => { if (confirm('删除字段「' + (f.label || f.name || '未命名') + '」吗？')) { fields.splice(i, 1); drawFields(); } }, fields.length === 1, 'danger'),
      ),
    );
    const block = element('div', { className: 'field-block' }, row);
    if (expanded === f) block.append(fieldSettings(f));
    table.append(block);
  });
}

const manifest = () => JSON.stringify({ modules }, null, 2);

function hint(message, error = false) {
  byId('hint').textContent = message;
  byId('hint').classList.toggle('error', error);
}

byId('add').onclick = () => {
  modules.push({ dataScope: scope(), fields: [nameField()] });
  showModule(modules.length - 1);
  byId('module').querySelector('input').focus();
  hint('新增模块默认带名称字段，并按本人及部门控制数据。');
};
byId('remove').onclick = () => {
  if (modules.length > 1 && confirm('从当前清单移除此模块？磁盘文件不受影响。')) {
    modules.splice(current, 1);
    showModule(Math.min(current, modules.length - 1));
  }
};
byId('addField').onclick = () => {
  active().fields.push({ type: 'string' });
  expanded = null;
  drawFields();
  byId('fields').lastChild.querySelector('input').focus();
};
byId('config').onsubmit = (event) => event.preventDefault();
byId('save').onclick = () => {
  const url = URL.createObjectURL(new Blob([manifest()], { type: 'application/json' }));
  element('a', { href: url, download: 'modules.json' }).click();
  setTimeout(() => URL.revokeObjectURL(url), 1000);
  hint('清单已下载，可使用 lambo create batch --schema modules.json --dry-run 预览。');
};
byId('load').onclick = () => byId('file').click();
byId('file').onchange = async (event) => {
  const file = event.target.files[0];
  event.target.value = '';
  if (!file) return;
  try {
    if (file.size > 2 * 1024 * 1024) throw new Error('配置文件不能超过 2 MiB');
    const raw = JSON.parse(await file.text());
    const list = raw?.modules ?? [raw];
    if (!Array.isArray(list) || !list.length || !list.every((m) => Array.isArray(m?.fields) && m.fields.length &&
      m.fields.every((f) => Object.hasOwn(types, f?.type) && (!f.options || (Array.isArray(f.options) && f.options.every((o) => o && typeof o === 'object')))))) {
      throw new Error('请选择含 fields 的字段定义或含 modules 的批量清单');
    }
    if (!confirm('载入 ' + list.length + ' 个模块并替换编辑区？未下载的修改会丢失。')) return;
    modules = list;
    showModule(0);
    hint('已导入 ' + file.name + '，预览时会检查所有模块。');
  } catch (error) {
    hint('导入失败 · ' + error.message, true);
  }
};

const review = byId('review');
const write = byId('write');
const result = byId('result');
let preview = '';

function compare(files) {
  const selectFile = byId('paths');
  const panes = byId('panes');
  selectFile.replaceChildren();
  files.forEach((file, index) => selectFile.add(new Option(file.status + '  ' + file.path, index)));
  selectFile.onchange = () => {
    const file = files[selectFile.selectedIndex];
    panes.replaceChildren();
    function pane(title, content) {
      panes.append(element('div', {}, title, element('pre', { tabIndex: 0, textContent: content })));
    }
    if (file.status === '冲突') pane('已有文件 · 保留原样', file.existing || '');
    pane('本次生成内容', file.content);
  };
  selectFile.selectedIndex = Math.max(0, files.findIndex((file) => file.status === '冲突'));
  selectFile.onchange();
  byId('comparison').hidden = false;
  byId('totals').textContent = ['新增', '一致', '冲突'].map((s) => s + ' ' + files.filter((f) => f.status === s).length).join(' · ');
}

async function run(generate) {
  if (generate && (!preview || !confirm('将上述新增文件写入当前项目？已有文件不会被覆盖。'))) return;
  if (!generate && !byId('config').reportValidity()) return;
  if (!review.open) review.showModal();
  byId('comparison').hidden = true;
  byId('totals').textContent = '';
  byId('root').textContent = '';
  byId('back').disabled = write.disabled = true;
  review.oncancel = (event) => event.preventDefault();
  result.textContent = generate ? '正在写入…' : '正在检查所有模块…';
  result.classList.remove('error');
  try {
    const headers = { 'Content-Type': 'application/json', Authorization: 'Bearer ' + token };
    if (generate) headers['X-Lambo-Preview'] = preview;
    preview = '';
    const response = await fetch(generate ? '/generate' : '/preview', { method: 'POST', headers, body: manifest() });
    if (!response.headers.get('Content-Type')?.includes('application/json')) throw new Error(await response.text());
    const data = await response.json();
    byId('root').textContent = data.root;
    if (data.files?.length) compare(data.files);
    if (!response.ok) throw new Error(data.message);
    preview = data.preview || '';
    write.disabled = !preview;
    result.textContent = data.message || (preview ? '核对代码后确认生成。本次只写入新增文件。' : '所有文件与当前项目一致，无需写入。');
  } catch (error) {
    result.classList.add('error');
    result.textContent = error instanceof TypeError ? '本机连接已断开，请检查终端中的配置器是否仍在运行。' : error.message;
  } finally {
    byId('back').disabled = false;
    review.oncancel = null;
  }
}

byId('back').onclick = () => review.close();
byId('preview').onclick = () => run(false);
write.onclick = () => run(true);
showModule(0);
