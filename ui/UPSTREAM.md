upstream: https://github.com/Zephyruso/zashboard
baseline-commit: a35833eec890c2aaa2bfe5f8797892a6998b4c78
baseline-tag: 见 git tag -l zashboard-* 或 upstream main tip
sync: git fetch upstream && git merge upstream/main
冲突面: 仅本仓库新增的 ui/src/panel/ 目录
