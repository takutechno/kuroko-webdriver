# プロジェクト運用

English (canonical): [operations.md](operations.md)

この文書は、開発の正本を private repository に保ったまま、ソースコードのみのベータ版を保守・公開する方法を定めます。

## 公開識別子と配布範囲

- 公開する owner と repository は `takutechno` と `github.com/takutechno/kuroko-webdriver` です。
- 実名、個人メールアドレス、所属、個人ドメイン、ローカルパス、無関係なアカウント名は原則非公開とし、export に含めません。
- 公開 commit と tag には、別途公開を承認した maintainer identity がない限り `Kuroko WebDriver <noreply@github.com>` を使います。
- ベータ版の配布は public GitHub repository と `v0.1.0-beta.4` などのソース tag に限定します。GitHub Release のバイナリ、npm、Homebrew、container、その他 package registry は対象外です。

## Repository 構成

- private repository を開発・記録の正本とします。
- official public repository は exporter の出力だけを持つ別 checkout とします。private の Git history、branch、Actions artifact、agent rule、計画、release tooling はコピーしません。
- 最初の public commit は private history を持たない root commit にします。2回目以降は export 差分を通常の public commit とし、利用者が beta 間の変更を確認できるようにします。
- Go module が official public 名を使うため、public repository 作成前に private GitHub repository を別の private 専用名へ変更する必要があります。既存 private repository の visibility を直接 public に変更してはいけません。

## 変更とcontributionの流れ

1. private 正本で変更を実装・検証し、cleanなsource treeをcommitします。
2. `--target staging`または`--target public`を明示してexportします。exporterは選択したcommitのmanifest分類済みfileだけを扱います。
3. export 差分をreviewし、そのtreeでrelease checkを実行します。
4. agentは通常、public branchとpull requestの作成までを担当できます。merge、tag、repository rename、repository settingの変更は、人間が事前に明示承認した範囲内でのみ実行できます。承認には対象repository、branchまたはtag、変更するsettingを含めます。明示承認がない場合は人間が実行します。
5. public pull requestを採用する場合は、同等の変更をprivate正本へ反映して再exportします。export treeがreview済みPR headと一致した場合だけmergeします。一致しない場合はmaintainer export PRで置き換え、contributorを明記します。

これにより、private commit metadataを公開せず、private正本とpublic release treeを同期します。

## Public repositoryの保護

- `main`への変更はpublic CIを必須にしたpull request経由で受け入れ、force push、branch/tagの削除を禁止します。
- public workflowはread-only permissionを維持し、外部contributorのpull requestへsecretを渡しません。
- repository作成時にDependabot alert/security update、secret scanning/push protection、private vulnerability reportingを有効化します。

## Release gate

各beta tagの前に以下を実施します。

- private repositoryで必須のrule検証とDocker-firstのfull test entrypointを実行する
- exporter regression testを実行し、manifest、private path、識別子、禁止文字列のauditを通す
- export差分をreviewし、secret、個人識別子、local path、private script、private計画への参照をscanする
- exported snapshotでNode plugin test、Docker test target、macOS arm64 buildを実行する
- dependency metadataに対して`npm audit`とGo vulnerability checkを実行する
- 公開予定commitとtagをfresh cloneして確認する
- READMEの制限、CHANGELOGのversion、benchmarkの主張が証拠と一致することを確認する

security、privacy、build、testの失敗はrelease blockerです。benchmark回帰は機能失敗を伴わない限り、該当するcost/token主張だけをblockします。

## 外部advisory検査

dependency名、module名、version、checksumはnpm、Go vulnerability database、GitHub Advisory serviceへ送信できます。source file、capture、prompt、credential、environment variable、secretは送信しません。releaseごとにtool、日付、結果を記録します。別の外部解析serviceを追加する場合は、先にmaintainerの明示判断を必要とします。

## 保守周期

- beta期間中は各release前、および少なくとも月1回、dependencyとadvisoryを確認します。
- browser reading、targeting、capture outputを変える場合は、決定論的なfunctional/payload benchmarkを再実行します。
- 有料の30ペアmodel評価は、model、料金、protocol、主要最適化が変わった場合に再実行し、文書だけのreleaseでは実行しません。
- 各beta tag前にChrome、Go、Node.js、integrationの互換性を確認します。
- 公開上の主張は`docs/benchmarks/`の再現可能な記録で裏付けられるものに限定します。
- agentがpublic branch/PRを作成するcredentialはpublic repositoryだけに限定し、既定ではmerge、tag、repository管理、secret管理の権限を与えません。一時的な権限昇格には、範囲を限定した人間の明示承認、対話的な人間認証、永続的なcredential変更を残さないことを求めます。

これは保守目標であり、SLAではありません。

## Security対応と復旧

- secretまたは個人情報の露出が疑われる場合はincidentとして扱い、公開を止め、影響するcredentialを失効・rotateし、調査用の証拠をprivateに保存します。
- commit、tag、repositoryを削除してもclone、cache、forkから消える保証はありません。history rewriteを主な防御策にしてはいけません。
- security fixは最新`main`へ最初に適用します。機密報告には、利用可能であればGitHub private vulnerability reportingを使います。
- 機密情報を含まない機能不良は、新しいbeta tagでforward fixします。既存tagを黙って差し替えません。
