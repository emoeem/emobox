<template>
  <div
    ref="host"
    class="json-config-editor"
    role="region"
    aria-label="sing-box JSON 配置编辑器"
  />
</template>

<script setup lang="ts">
import { basicSetup, EditorView } from 'codemirror'
import { json } from '@codemirror/lang-json'
import { Compartment } from '@codemirror/state'
import { onBeforeUnmount, onMounted, ref, watch } from 'vue'

const props = withDefaults(defineProps<{ modelValue: string; disabled?: boolean }>(), {
  disabled: false,
})
const emit = defineEmits<{ 'update:modelValue': [value: string] }>()
const host = ref<HTMLElement | null>(null)
let view: EditorView | null = null
const editable = new Compartment()

onMounted(() => {
  if (!host.value) return
  view = new EditorView({
    doc: props.modelValue,
    extensions: [
      basicSetup,
      json(),
      EditorView.lineWrapping,
      editable.of(EditorView.editable.of(!props.disabled)),
      EditorView.theme({
        '&': {
          height: 'min(62vh, 680px)',
          color: 'var(--color-base-content)',
          backgroundColor: 'var(--color-base-200)',
          fontSize: '12px',
        },
        '.cm-scroller': {
          overflow: 'auto',
          fontFamily: 'ui-monospace, SFMono-Regular, Menlo, monospace',
        },
        '.cm-gutters': {
          backgroundColor: 'var(--color-base-200)',
          color: 'color-mix(in srgb, var(--color-base-content) 42%, transparent)',
          border: 'none',
        },
        '.cm-activeLineGutter': {
          backgroundColor: 'color-mix(in srgb, var(--color-primary) 10%, transparent)',
        },
        '.cm-activeLine': {
          backgroundColor: 'color-mix(in srgb, var(--color-primary) 5%, transparent)',
        },
        '.cm-content': { padding: '10px 0' },
        '.cm-line': { padding: '0 12px' },
        '.cm-cursor': { borderLeftColor: 'var(--color-primary)' },
        '&.cm-focused': {
          outline: '2px solid color-mix(in srgb, var(--color-primary) 35%, transparent)',
          outlineOffset: '-2px',
        },
      }),
      EditorView.updateListener.of((update) => {
        if (update.docChanged) emit('update:modelValue', update.state.doc.toString())
      }),
    ],
    parent: host.value,
  })
})

watch(
  () => props.modelValue,
  (value) => {
    if (!view || value === view.state.doc.toString()) return
    view.dispatch({
      changes: { from: 0, to: view.state.doc.length, insert: value },
    })
  },
)

watch(
  () => props.disabled,
  (disabled) => {
    if (!view) return
    view.dispatch({ effects: editable.reconfigure(EditorView.editable.of(!disabled)) })
  },
)

onBeforeUnmount(() => {
  view?.destroy()
  view = null
})
</script>

<style>
.json-config-editor {
  overflow: hidden;
  border: 1px solid var(--color-base-border);
  border-radius: 0.75rem;
  background: var(--color-base-200);
}
.json-config-editor .cm-editor {
  width: 100%;
}
</style>
