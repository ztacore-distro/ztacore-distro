import * as vscode from 'vscode';

export function activate(context: vscode.ExtensionContext) {
  const output = vscode.window.createOutputChannel('ZTA Core Cedar');
  output.appendLine('ZTA Core Cedar extension activated.');
  context.subscriptions.push(output);
}

export function deactivate() {}
