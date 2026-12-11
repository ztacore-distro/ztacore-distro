import * as vscode from 'vscode';
import { LanguageClient, LanguageClientOptions, ServerOptions, TransportKind } from 'vscode-languageclient/node';
import * as path from 'path';

let client: LanguageClient | undefined;

export function activate(context: vscode.ExtensionContext) {
  const output = vscode.window.createOutputChannel('ZTA Core Cedar');
  output.appendLine('ZTA Core Cedar extension activated.');

  const config = vscode.workspace.getConfiguration('ztacore.cedar');
  const lspPath = config.get<string>('lspPath', 'cedar-lsp');

  const serverOptions: ServerOptions = {
    run: { command: lspPath, transport: TransportKind.stdio },
    debug: { command: lspPath, transport: TransportKind.stdio },
  };

  const clientOptions: LanguageClientOptions = {
    documentSelector: [{ scheme: 'file', language: 'cedar' }],
    synchronize: {
      fileEvents: vscode.workspace.createFileSystemWatcher('**/*.cedar'),
    },
    outputChannel: output,
  };

  client = new LanguageClient('ztacoreCedar', 'ZTA Core Cedar', serverOptions, clientOptions);
  client.start();
  context.subscriptions.push(client);

  context.subscriptions.push(output);
}

export function deactivate(): Thenable<void> | undefined {
  if (!client) {
    return undefined;
  }
  return client.stop();
}