<script>
  import logo from '../icons/logo.svg'
  import navDisc from '../icons/nav-disc.svg'

  export let variant = 'nav'
  export let size = 28
</script>

{#if variant === 'nav'}
  <img class="logo" src={navDisc} width={size} height={size} alt="" data-logo="nav" />
{:else}
  <img class="logo" src={logo} width={size} height={size} alt="" data-logo="app" />
{/if}

<style>
  .logo {
    display: block;
    object-fit: contain;
    border-radius: 50%;
  }
</style>
