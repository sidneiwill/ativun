<script setup>
import { computed, onMounted, reactive, ref } from 'vue'
import { patrimonyApi } from './api'

const sections = [
  { key: 'orgaos', endpoint: 'agencies', label: 'Órgãos', code: 'ORG', description: 'Entidades gestoras do patrimônio.', editable: true },
  { key: 'unidades', endpoint: 'units', label: 'Unidades', code: 'UND', description: 'Pontos operacionais cadastrados.', editable: true },
  { key: 'bens', endpoint: 'assets', label: 'Bens', code: 'BEM', description: 'Acervo patrimonial cadastrado na base.', editable: false },
  { key: 'responsaveis', endpoint: 'people-in-charge', label: 'Responsáveis', code: 'RSP', description: 'Pessoas vinculadas à guarda de bens.', editable: false },
]

const activeKey = ref('orgaos')
const records = reactive({ orgaos: [], unidades: [], bens: [], responsaveis: [] })
const loading = reactive({ orgaos: false, unidades: false, bens: false, responsaveis: false })
const error = ref('')
const notice = ref('')
const form = reactive({ name: '' })
const editingId = ref(null)
const formInput = ref(null)
const currentUser = { name: 'Marina Alves', initials: 'MA' }

const active = computed(() => sections.find((section) => section.key === activeKey.value))
const activeRecords = computed(() => records[activeKey.value])
const totalRecords = computed(() => sections.reduce((total, section) => total + records[section.key].length, 0))
const isEditing = computed(() => editingId.value !== null)

function labelFor(key) {
  return sections.find((section) => section.key === key).label
}

function recordTitle(record) {
  return active.value.key === 'bens' ? record.description : record.name
}

function recordMeta(record) {
  if (active.value.key === 'bens') {
    const responsible = records.responsaveis.find((person) => person.id === record.person_in_charge_id)
    return `${record.id_plate || 'SEM PLACA'} · ${responsible?.name || 'Sem responsável identificado'}`
  }
  return active.value.key === 'responsaveis' ? record.email || 'E-mail não informado' : String(record.id).slice(0, 8)
}

function showNotice(message) {
  notice.value = message
  window.setTimeout(() => { if (notice.value === message) notice.value = '' }, 3200)
}

async function load(key) {
  loading[key] = true
  error.value = ''
  try {
    records[key] = await patrimonyApi.list(sections.find((section) => section.key === key).endpoint)
  } catch (cause) {
    error.value = `Não foi possível carregar ${labelFor(key).toLowerCase()}: ${cause.message}`
  } finally {
    loading[key] = false
  }
}

async function loadAll() {
  await Promise.all(sections.map((section) => load(section.key)))
}

function selectSection(key) {
  activeKey.value = key
  cancelEdit()
}

function beginEdit(record) {
  if (!active.value.editable) return
  editingId.value = record.id
  form.name = record.name
  requestAnimationFrame(() => formInput.value?.focus())
}

function cancelEdit() {
  editingId.value = null
  form.name = ''
}

async function save() {
  if (!active.value.editable) return
  const name = form.name.trim()
  if (!name) {
    error.value = 'Informe um nome antes de salvar.'
    formInput.value?.focus()
    return
  }

  error.value = ''
  try {
    if (isEditing.value) {
      await patrimonyApi.update(active.value.endpoint, editingId.value, { name })
      showNotice(`${active.value.label.slice(0, -1)} atualizado com sucesso.`)
    } else {
      await patrimonyApi.create(active.value.endpoint, { name })
      showNotice(`${active.value.label.slice(0, -1)} cadastrado com sucesso.`)
    }
    cancelEdit()
    await load(activeKey.value)
  } catch (cause) {
    error.value = `Não foi possível salvar: ${cause.message}`
  }
}

async function destroy(record) {
  if (!active.value.editable) return
  if (!window.confirm(`Remover “${record.name}”? Esta ação não pode ser desfeita.`)) return
  error.value = ''
  try {
    await patrimonyApi.remove(active.value.endpoint, record.id)
    showNotice(`${active.value.label.slice(0, -1)} removido.`)
    await load(activeKey.value)
  } catch (cause) {
    error.value = `Não foi possível remover: ${cause.message}`
  }
}

onMounted(loadAll)
</script>

<template>
  <a class="skip-link" href="#workspace">Pular para o conteúdo</a>
  <div class="app-shell">
    <aside class="sidebar" aria-label="Navegação principal">
      <div class="brand"><span class="brand-mark">A</span><span>ATIVUN</span></div>
      <p class="eyebrow">Sistema patrimonial</p>

      <nav class="nav-list" aria-label="Cadastros">
        <button
          v-for="section in sections"
          :key="section.key"
          class="nav-item"
          :class="{ active: activeKey === section.key }"
          :aria-current="activeKey === section.key ? 'page' : undefined"
          @click="selectSection(section.key)"
        >
          <span>{{ section.label }}</span><b>{{ String(records[section.key].length).padStart(2, '0') }}</b>
        </button>
      </nav>

      <div class="sidebar-foot">
        <div class="current-user" aria-label="Usuário atual">
          <span class="user-avatar" aria-hidden="true">{{ currentUser.initials }}</span>
          <div class="user-details">
            <strong>{{ currentUser.name }}</strong>
          </div>
          <button
            type="button"
            class="logout-control"
            aria-label="Sair da sessão indisponível"
            title="Sair da sessão"
            disabled
          >
            <svg viewBox="0 0 24 24" aria-hidden="true"><path d="M10 5H5v14h5M14 8l4 4-4 4M9 12h9" /></svg>
          </button>
        </div>
        <div class="api-status">
          <span><i class="status-dot" aria-hidden="true"></i> API LOCAL</span>
          <small>v0.1 / gestão</small>
        </div>
      </div>
    </aside>

    <main id="workspace" class="workspace">
      <header class="masthead">
        <div>
          <p class="eyebrow">Painel de cadastros · 01</p>
          <h1>Controle a base.<br /><em>Movimente o patrimônio.</em></h1>
        </div>
        <button class="refresh-button" :disabled="Object.values(loading).some(Boolean)" @click="loadAll">
          <span aria-hidden="true">↻</span> Atualizar dados
        </button>
      </header>

      <section class="metric-rail" aria-label="Resumo dos cadastros">
        <article><span>Total registrado</span><strong>{{ String(totalRecords).padStart(2, '0') }}</strong><i>ENTIDADES</i></article>
        <article><span>Em foco</span><strong>{{ String(activeRecords.length).padStart(2, '0') }}</strong><i>{{ active.code }}</i></article>
        <article class="signal"><span>Sistema</span><strong>ON</strong><i>API / 8080</i></article>
      </section>

      <p v-if="error" class="message error" role="alert">{{ error }}</p>
      <p v-if="notice" class="message success" role="status">{{ notice }}</p>

      <section class="content-grid">
        <section class="registry-panel" :aria-labelledby="`${active.key}-title`">
          <div class="panel-heading">
            <div><p class="eyebrow">{{ active.code }} / REGISTROS</p><h2 :id="`${active.key}-title`">{{ active.label }}</h2></div>
            <span class="count-badge">{{ activeRecords.length }} ITENS</span>
          </div>

          <div v-if="loading[active.key]" class="state-card" aria-live="polite">Consultando registros…</div>
          <div v-else-if="activeRecords.length === 0" class="state-card empty"><strong>Nenhum registro.</strong><span>{{ active.editable ? 'Use o formulário ao lado para iniciar esta base.' : 'A API ainda não retornou itens para esta visualização.' }}</span></div>
          <ul v-else class="record-list">
            <li v-for="(record, index) in activeRecords" :key="record.id" class="record-row">
              <span class="row-index">{{ String(index + 1).padStart(2, '0') }}</span>
              <strong>{{ recordTitle(record) }}</strong>
              <code>{{ recordMeta(record) }}</code>
              <div v-if="active.editable" class="row-actions">
                <button @click="beginEdit(record)">Editar</button>
                <button class="danger" @click="destroy(record)">Remover</button>
              </div>
            </li>
          </ul>
        </section>

        <aside v-if="active.editable" class="form-panel" aria-labelledby="form-title">
          <p class="eyebrow">{{ isEditing ? 'EDIÇÃO' : 'NOVO REGISTRO' }}</p>
          <h2 id="form-title">{{ isEditing ? `Editar ${active.label.slice(0, -1)}` : `Cadastrar ${active.label.slice(0, -1)}` }}</h2>
          <p>{{ active.description }}</p>
          <form @submit.prevent="save">
            <label for="name">Nome</label>
            <input id="name" ref="formInput" v-model="form.name" maxlength="255" autocomplete="off" placeholder="Ex.: Secretaria de Administração" />
            <div class="form-actions">
              <button v-if="isEditing" type="button" class="secondary" @click="cancelEdit">Cancelar</button>
              <button type="submit" class="primary">{{ isEditing ? 'Salvar alteração' : 'Adicionar registro' }} <span>→</span></button>
            </div>
          </form>
          <div class="form-note"><span>!</span> Alterações são enviadas diretamente para a API local.</div>
        </aside>
        <aside v-else class="form-panel read-only-panel" aria-labelledby="form-title">
          <p class="eyebrow">VISUALIZAÇÃO</p>
          <h2 id="form-title">Consulta direta</h2>
          <p>Esta seção é somente leitura. Os dados exibidos são carregados diretamente da API patrimonial.</p>
          <dl class="detail-list">
            <div><dt>Recurso</dt><dd>{{ active.endpoint }}</dd></div>
            <div><dt>Registros</dt><dd>{{ String(activeRecords.length).padStart(2, '0') }}</dd></div>
            <div><dt>Modo</dt><dd>GET / somente leitura</dd></div>
          </dl>
          <button class="primary" :disabled="loading[active.key]" @click="load(active.key)">Atualizar visualização <span>↻</span></button>
        </aside>
      </section>
    </main>
  </div>
</template>
