# 開発経緯

English (canonical): [project-history.md](project-history.md)

Kuroko WebDriverは、AIによるブラウザ操作を対象にした、local Chrome CDP command-line toolとして始まりました。公開ベータ版では、browser操作を確認可能かつ制限可能にし、agent利用時のコストを抑えることを重視しています。

## 設計上の節目

- 専用local Chrome profileを中心に、navigation、read、extract、interaction、capture、tab選択を追加しました。
- CostとSafetyを最重要指標にしました。曖昧なlabel操作は停止し、capture outputには上限を設け、操作結果には明示的なpost-action evidenceを含めます。
- full-pageの再探索を避けるため、scoped readと再利用可能なrefを追加しました。page stateが変わった後のstale refは拒否します。
- OpenClawとCodex MCPの連携を追加しました。readとnavigationは既定で利用でき、状態変更を伴うactionには明示的なopt-inが必要です。

## 検証上の節目

- 決定論的なlocal workflowでは、full-page baselineに対してscoped/ref workflowのbrowser payloadを98.4%削減しました。
- 5種類のlocal task shapeで30ペアのCodex CLI評価を行い、whole-run tokenを中央値6.73%、p10で6.55%削減し、成功率の低下はありませんでした。
- この評価の料金snapshotを使ったpaired workflowでは、model credit消費を12.43%削減しました。

数値は[検証方法](validation-methodology.ja.md)に記録したprotocol、model、task corpus、料金、日付に固有です。ベータ版の根拠であり、すべてのmodel、page、runtimeで同じ結果を保証するものではありません。

## 公開モデル

public repositoryはreview済みのhistoryless source snapshotから始めます。agent rule、local運用詳細、個人識別子を誤って公開しないため、privateの開発履歴はprivateに残します。公開する価値のある判断と検証結果は、この文書、CHANGELOG、public documentationに記録します。
