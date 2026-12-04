<div class="settings-screen">
  <card>
    <header>settings</header>
    <list>
      <row>
        <label>trash review items</label>
        <switch checked={true} />
      </row>
      <row>
        <label>ai session threshold</label>
        <input type=number value=90 min=1 max=365 />
      </row>
      <row>
        <label>project roots</label>
        <button class=add>add root</button>
        <list class=roots></list>
      </row>
      <row>
        <label>reduce motion</label>
        <switch checked={false} id=reduce-motion />
      </row>
      <row>
        <label>install desktop entry</label>
        <button class=quiet>install</button>
      </row>
      <row>
        <label>about</label>
        <text>arch-clear v{VERSION}</text>
      </row>
    </list>
  </card>
</div>
