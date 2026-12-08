module tellurion-devkit

go 1.26.11

// 只依赖纯形状包（probes 的「负结论可表达」探针要真的 marshal 一次）。
// 版本与 core 的 pin 保持一致：契约漂移要先在 core 立项，不在本仓私自升。
require github.com/ruoxizhnya/tellurion-contracts v0.32.0
