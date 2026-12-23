<script>
  // 出演角色列表：把一部作品内的出演职务按「出演方式 + 角色类型」归并成行，
  // 如「CV｜主角｜芙莉莲 フリーレン」，避免多角色作品重复标注。
  // roles 为 /persons/:id/roles 中 cv=true 的职务，顺序由后端排好（主角在前）。
  // 角色名优先显示中文名、原名随后；未收录中文名时只显示原名。点击打开角色详情抽屉。
  import Highlight from './Highlight.svelte'
  import { openDetail } from '../lib/detail.svelte.js'

  let { roles = [], q = '' } = $props()

  const lines = $derived.by(() => {
    const map = new Map()
    for (const { character: c } of roles) {
      const key = `${c.cast_type}:${c.char_type}`
      if (!map.has(key)) map.set(key, { key, cast: c.cast_type_name, type: c.char_type, typeName: c.char_type_name, chars: [] })
      map.get(key).chars.push(c)
    }
    return [...map.values()]
  })

  // 主角粉底、配角灰底、其余仅描边；文字始终给出类型，不单靠颜色区分。
  // 底色均取浅色 + 深字：筛选高亮会在文字下铺浅底，白字徽标会看不清。
  const TYPE_CLS = {
    1: 'bg-sakura-200 font-medium text-sakura-800 dark:bg-sakura-500/35 dark:text-sakura-100',
    2: 'bg-neutral-200/70 text-neutral-700 dark:bg-white/10 dark:text-neutral-300'
  }
  const OTHER_CLS = 'text-neutral-500 ring-1 ring-inset ring-neutral-300 dark:text-neutral-400 dark:ring-white/15'
</script>

<div class="grid gap-y-1 text-xs">
  {#each lines as l (l.key)}
    <div class="flex items-baseline gap-x-2">
      <span class="w-6 shrink-0 text-neutral-500 dark:text-neutral-400"><Highlight text={l.cast} {q} scope="filter" /></span>
      {#if l.typeName}
        <span class={`shrink-0 rounded px-1.5 py-0.5 text-[11px] leading-none ${TYPE_CLS[l.type] ?? OTHER_CLS}`}><Highlight text={l.typeName} {q} scope="filter" /></span>
      {/if}
      <span class="flex min-w-0 flex-wrap gap-x-3 gap-y-0.5">
        {#each l.chars as c (c.id)}
          <button
            type="button"
            class="min-w-0 cursor-pointer text-left text-neutral-800 hover:text-sakura-600 hover:underline dark:text-neutral-200 dark:hover:text-sakura-400"
            title={`查看角色「${c.name_cn || c.name}」`}
            onclick={() => openDetail('character', c.id, c)}
          ><Highlight text={c.name_cn || c.name || `#${c.id}`} {q} scope="filter" />{#if c.name_cn && c.name_cn !== c.name}<span class="ml-1 text-neutral-400 dark:text-neutral-500"><Highlight text={c.name} {q} scope="filter" /></span>{/if}</button>
        {/each}
      </span>
    </div>
  {/each}
</div>
