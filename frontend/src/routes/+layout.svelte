<script lang="ts">
  let { children } = $props();
</script>

<nav>
  <a href="/decks">Decks</a>
  <a href="/review">Review</a>
</nav>

<div class="content">
  {@render children()}
</div>

<style>
  nav { display: flex; gap: 1rem; padding: 1rem; border-bottom: 1px solid #eee; }
  .content { padding: 1rem; }
</style>
