{
  lib,
  buildGoModule,
  nano,
}:
buildGoModule {
  pname = "markdown-todo-viewer";
  version = "0.1.0";
  src = lib.cleanSource ./.;
  vendorHash = "sha256-TUbaUoqDZoQTkcOMtoE/FlAiqkWN+x49JeGkDguh2UU=";
  ldflags = [ "-X main.nano=${lib.getExe nano}" ];
  postInstall = ''
    ln -s markdown-todo-viewer "$out/bin/checklist-view"
  '';
  meta = {
    description = "Live terminal viewer and editor for Markdown checklists";
    mainProgram = "markdown-todo-viewer";
    license = lib.licenses.mit;
    platforms = lib.platforms.unix;
  };
}
