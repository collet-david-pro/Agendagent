<script lang="ts">
  let { a, grand = false }: { a: { nom: string; prenom: string; couleur: string }; grand?: boolean } = $props()
</script>

<span class="av" class:big={grand} style="--c:{a.couleur}" aria-hidden="true">{(a.prenom[0] ?? '') + (a.nom[0] ?? '')}</span>
