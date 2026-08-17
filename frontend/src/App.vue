<script setup>
import { computed, onMounted, reactive, ref } from 'vue'
import { patrimonyApi } from './api'

const sections = [
  { key: 'orgaos', endpoint: 'agencies', label: 'Órgãos', singular: 'Órgão', code: 'ORG', description: 'Entidades gestoras do patrimônio.', editable: true },
  { key: 'unidades', endpoint: 'units', label: 'Unidades', singular: 'Unidade', code: 'UND', description: 'Pontos operacionais cadastrados.', editable: true },
  { key: 'bens', endpoint: 'assets', label: 'Bens', singular: 'Bem', code: 'BEM', description: 'Acervo patrimonial cadastrado na base.', editable: false },
  { key: 'responsaveis', endpoint: 'people-in-charge', label: 'Responsáveis', singular: 'Responsável', code: 'RSP', description: 'Pessoas vinculadas à guarda de bens.', editable: false, creatable: true },
]

const activeKey = ref('orgaos')
const records = reactive({ orgaos: [], unidades: [], bens: [], responsaveis: [] })
const loading = reactive({ orgaos: false, unidades: false, bens: false, responsaveis: false })
const error = ref('')
const notice = ref('')
const form = reactive({ name: '', email: '' })
const assetForm = reactive({ description: '', id_plate: '', acquisition_date: '', condition: 'good', agency_id: '', unit_id: '', person_in_charge_id: '' })
const referenceSearch = reactive({ agency: '', unit: '', person: '' })
const editingId = ref(null)
const formInput = ref(null)
const assetDialog = ref(null)
const assetModalOpen = ref(false)
const currentUser = { name: 'Marina Alves', initials: 'MA' }

const active = computed(() => sections.find((section) => section.key === activeKey.value))
const activeRecords = computed(() => records[activeKey.value])
const isEditing = computed(() => editingId.value !== null)
const canUseForm = computed(() => active.value.editable || active.value.creatable)
const filteredAgencies = computed(() => filterReferences(records.orgaos, referenceSearch.agency))
const filteredUnits = computed(() => filterReferences(records.unidades, referenceSearch.unit))
const filteredPeople = computed(() => filterReferences(records.responsaveis, referenceSearch.person))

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

function referenceName(items, id, fallback = 'Não vinculado') {
  return items.find((item) => item.id === id)?.name || fallback
}

function conditionLabel(condition) {
  return ({ excellent: 'Excelente', good: 'Bom', fair: 'Regular', poor: 'Ruim', very_poor: 'Muito ruim', out_of_service: 'Fora de serviço' })[condition] || condition || 'Não informado'
}

function filterReferences(items, query) {
  const normalized = query.trim().toLocaleLowerCase('pt-BR')
  return normalized ? items.filter((item) => `${item.name} ${item.email || ''}`.toLocaleLowerCase('pt-BR').includes(normalized)) : items
}

function selectedName(items, id) {
  return items.find((item) => item.id === id)?.name || 'Selecionar'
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

async function openAssetModal() {
  error.value = ''
  await Promise.all(['orgaos', 'unidades', 'responsaveis'].map((key) => load(key)))
  assetModalOpen.value = true
  requestAnimationFrame(() => assetDialog.value?.focus())
}

function closeAssetModal() {
  assetModalOpen.value = false
  Object.assign(assetForm, { description: '', id_plate: '', acquisition_date: '', condition: 'good', agency_id: '', unit_id: '', person_in_charge_id: '' })
  Object.assign(referenceSearch, { agency: '', unit: '', person: '' })
}

async function saveAsset() {
  const required = [assetForm.description, assetForm.id_plate, assetForm.agency_id, assetForm.unit_id, assetForm.condition]
  if (required.some((value) => !value.trim())) {
    error.value = 'Preencha nome, placa, órgão, unidade e estado do bem.'
    return
  }

  const payload = {
    description: assetForm.description.trim(),
    id_plate: assetForm.id_plate.trim(),
    agency_id: assetForm.agency_id,
    unit_id: assetForm.unit_id,
    person_in_charge_id: assetForm.person_in_charge_id || null,
    condition: assetForm.condition,
    is_active: true,
  }
  if (assetForm.acquisition_date) payload.acquisition_date = assetForm.acquisition_date

  try {
    await patrimonyApi.create('assets', payload)
    closeAssetModal()
    await load('bens')
    showNotice('Bem cadastrado com sucesso.')
  } catch (cause) {
    error.value = `Não foi possível cadastrar o bem: ${cause.message}`
  }
}

function beginEdit(record) {
  if (!active.value.editable) return
  editingId.value = record.id
  form.name = record.name
  form.email = record.email || ''
  requestAnimationFrame(() => formInput.value?.focus())
}

function cancelEdit() {
  editingId.value = null
  form.name = ''
  form.email = ''
}

async function save() {
  if (!canUseForm.value) return
  const name = form.name.trim()
  if (!name) {
    error.value = 'Informe um nome antes de salvar.'
    formInput.value?.focus()
    return
  }

  const payload = { name }
  if (active.value.key === 'responsaveis') {
    const email = form.email.trim()
    if (!email) {
      error.value = 'Informe o e-mail do responsável.'
      return
    }
    payload.email = email
  }

  error.value = ''
  try {
    if (isEditing.value) {
      await patrimonyApi.update(active.value.endpoint, editingId.value, payload)
      showNotice(`${active.value.singular} atualizado com sucesso.`)
    } else {
      await patrimonyApi.create(active.value.endpoint, payload)
      showNotice(`${active.value.singular} cadastrado com sucesso.`)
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
    showNotice(`${active.value.singular} removido.`)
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
        <button class="refresh-button" :disabled="Object.values(loading).some(Boolean)" @click="loadAll">
          <span aria-hidden="true">↻</span> Atualizar dados
        </button>
      </header>

      <p v-if="error" class="message error" role="alert">{{ error }}</p>
      <p v-if="notice" class="message success" role="status">{{ notice }}</p>

      <section class="content-grid" :class="{ 'assets-layout': active.key === 'bens' }">
        <section class="registry-panel" :aria-labelledby="`${active.key}-title`">
          <div class="panel-heading">
            <div><p class="eyebrow">{{ active.code }} / REGISTROS</p><h2 :id="`${active.key}-title`">{{ active.label }}</h2></div>
            <div class="panel-actions">
              <span class="count-badge">{{ activeRecords.length }} ITENS</span>
              <button v-if="active.key === 'bens'" class="asset-create-button" @click="openAssetModal">+ Cadastrar bem</button>
            </div>
          </div>

          <div v-if="loading[active.key]" class="state-card" aria-live="polite">Consultando registros…</div>
          <div v-else-if="activeRecords.length === 0" class="state-card empty"><strong>Nenhum registro.</strong><span>{{ active.key === 'bens' ? 'Use “Cadastrar bem” para registrar o primeiro item patrimonial.' : canUseForm ? 'Use o formulário ao lado para iniciar esta base.' : 'A API ainda não retornou itens para esta visualização.' }}</span></div>
          <div v-else-if="active.key === 'bens'" class="asset-table-wrap">
            <table class="asset-table">
              <thead><tr><th>Bem</th><th>Órgão / Unidade</th><th>Responsável</th><th>Estado</th><th>Situação</th></tr></thead>
              <tbody>
                <tr v-for="asset in activeRecords" :key="asset.id">
                  <td><strong>{{ asset.description }}</strong><code>{{ asset.id_plate || 'SEM PLACA' }}</code></td>
                  <td><span>{{ referenceName(records.orgaos, asset.agency_id, 'Órgão não encontrado') }}</span><small>{{ referenceName(records.unidades, asset.unit_id, 'Unidade não encontrada') }}</small></td>
                  <td>{{ referenceName(records.responsaveis, asset.person_in_charge_id, 'Sem responsável') }}</td>
                  <td><span class="condition-chip" :data-condition="asset.condition">{{ conditionLabel(asset.condition) }}</span></td>
                  <td><span class="status-chip" :class="{ inactive: !asset.is_active }"><i></i>{{ asset.is_active ? 'Ativo' : 'Baixado' }}</span></td>
                </tr>
              </tbody>
            </table>
          </div>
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

        <aside v-if="canUseForm" class="form-panel" aria-labelledby="form-title">
          <p class="eyebrow">{{ isEditing ? 'EDIÇÃO' : 'NOVO REGISTRO' }}</p>
          <h2 id="form-title">{{ isEditing ? `Editar ${active.singular}` : `Cadastrar ${active.singular}` }}</h2>
          <p>{{ active.description }}</p>
          <form @submit.prevent="save">
            <label for="name">Nome</label>
            <input id="name" ref="formInput" v-model="form.name" maxlength="255" autocomplete="off" placeholder="Ex.: Secretaria de Administração" />
            <template v-if="active.key === 'responsaveis'">
              <label for="email">E-mail</label>
              <input id="email" v-model="form.email" type="email" maxlength="255" autocomplete="email" placeholder="nome@orgao.gov.br" />
            </template>
            <div class="form-actions">
              <button v-if="isEditing" type="button" class="secondary" @click="cancelEdit">Cancelar</button>
              <button type="submit" class="primary">{{ isEditing ? 'Salvar alteração' : `Adicionar ${active.singular}` }} <span>→</span></button>
            </div>
          </form>
          <div class="form-note"><span>!</span> Alterações são enviadas diretamente para a API local.</div>
        </aside>
        <aside v-else-if="active.key !== 'bens'" class="form-panel read-only-panel" aria-labelledby="form-title">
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

  <Teleport to="body">
    <div v-if="assetModalOpen" class="modal-backdrop" @click.self="closeAssetModal">
      <section ref="assetDialog" class="asset-modal" role="dialog" aria-modal="true" aria-labelledby="asset-modal-title" tabindex="-1" @keydown.esc="closeAssetModal">
        <header class="modal-header">
          <div><p class="eyebrow">NOVO BEM / CADASTRO</p><h2 id="asset-modal-title">Registrar patrimônio</h2></div>
          <button class="modal-close" aria-label="Fechar cadastro de bem" @click="closeAssetModal">×</button>
        </header>

        <form class="asset-form" @submit.prevent="saveAsset">
          <div class="asset-basics">
            <label>Nome do bem<input v-model="assetForm.description" required maxlength="255" placeholder="Ex.: Notebook Dell Latitude" /></label>
            <label>Placa patrimonial<input v-model="assetForm.id_plate" required maxlength="255" placeholder="PAT-000123" /></label>
            <label>Data de aquisição<input v-model="assetForm.acquisition_date" type="date" /></label>
            <label>Estado
              <select v-model="assetForm.condition">
                <option value="excellent">Excelente</option><option value="good">Bom</option><option value="fair">Regular</option><option value="poor">Ruim</option><option value="very_poor">Muito ruim</option><option value="out_of_service">Fora de serviço</option>
              </select>
            </label>
          </div>

          <div class="reference-grid">
            <fieldset class="reference-picker">
              <legend>Órgão <b>*</b></legend>
              <input v-model="referenceSearch.agency" type="search" placeholder="Buscar órgão…" aria-label="Buscar órgão" />
              <div class="picker-selection">{{ selectedName(records.orgaos, assetForm.agency_id) }}</div>
              <div class="reference-options" role="listbox" aria-label="Órgãos cadastrados">
                <button v-for="agency in filteredAgencies" :key="agency.id" type="button" :class="{ selected: assetForm.agency_id === agency.id }" @click="assetForm.agency_id = agency.id">{{ agency.name }}<span>{{ String(agency.id).slice(0, 8) }}</span></button>
                <p v-if="filteredAgencies.length === 0">Nenhum órgão encontrado.</p>
              </div>
            </fieldset>
            <fieldset class="reference-picker">
              <legend>Unidade <b>*</b></legend>
              <input v-model="referenceSearch.unit" type="search" placeholder="Buscar unidade…" aria-label="Buscar unidade" />
              <div class="picker-selection">{{ selectedName(records.unidades, assetForm.unit_id) }}</div>
              <div class="reference-options" role="listbox" aria-label="Unidades cadastradas">
                <button v-for="unit in filteredUnits" :key="unit.id" type="button" :class="{ selected: assetForm.unit_id === unit.id }" @click="assetForm.unit_id = unit.id">{{ unit.name }}<span>{{ String(unit.id).slice(0, 8) }}</span></button>
                <p v-if="filteredUnits.length === 0">Nenhuma unidade encontrada.</p>
              </div>
            </fieldset>
            <fieldset class="reference-picker">
              <legend>Responsável <small>opcional</small></legend>
              <input v-model="referenceSearch.person" type="search" placeholder="Buscar responsável…" aria-label="Buscar responsável" />
              <div class="picker-selection">{{ selectedName(records.responsaveis, assetForm.person_in_charge_id) }}</div>
              <div class="reference-options" role="listbox" aria-label="Responsáveis cadastrados">
                <button type="button" :class="{ selected: !assetForm.person_in_charge_id }" @click="assetForm.person_in_charge_id = ''">Sem responsável</button>
                <button v-for="person in filteredPeople" :key="person.id" type="button" :class="{ selected: assetForm.person_in_charge_id === person.id }" @click="assetForm.person_in_charge_id = person.id">{{ person.name }}<span>{{ person.email || String(person.id).slice(0, 8) }}</span></button>
                <p v-if="filteredPeople.length === 0">Nenhum responsável encontrado.</p>
              </div>
            </fieldset>
          </div>

          <footer class="modal-footer"><button type="button" class="secondary" @click="closeAssetModal">Cancelar</button><button type="submit" class="primary">Cadastrar bem <span>→</span></button></footer>
        </form>
      </section>
    </div>
  </Teleport>
</template>
