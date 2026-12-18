package route

import (
	"context"
	"github.com/onsi/ginkgo/v2"
	"github.com/onsi/gomega"
	"k8s.io/api/core/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/util/wait"
	"k8s.io/client-go/util/retry"
	ctrlCfg "k8s.io/cloud-provider-alibaba-cloud/pkg/config"
	"k8s.io/cloud-provider-alibaba-cloud/pkg/controller/helper"
	"k8s.io/cloud-provider-alibaba-cloud/test/e2e/framework"
	"k8s.io/cloud-provider-alibaba-cloud/test/e2e/options"
	"strings"
	"time"
)

func RunRouteControllerTestCases(f *framework.Framework) {
	ginkgo.Describe("route controller", ginkgo.Serial, ginkgo.Label("cluster-serial"), func() {

		ginkgo.Context("reconcile", func() {
			ginkgo.It("route-reconcile", func() {
				err := f.ExpectRouteEqual()
				gomega.Expect(err).To(gomega.BeNil())
			})
		})

		ginkgo.Context("remove route entry", func() {
			ginkgo.It("remove route entry", func() {
				node, err := f.Client.KubeClient.GetLatestNode()
				gomega.Expect(err).To(gomega.BeNil())
				gomega.Expect(node).NotTo(gomega.BeNil())
				err = f.DeleteRouteEntry(node)
				gomega.Expect(err).To(gomega.BeNil())

				err = f.ExpectRouteEqual()
				gomega.Expect(err).To(gomega.BeNil())
			})
		})

		ginkgo.Context("conflict route entry", func() {
			ginkgo.It("conflict route entry", func() {
				nodes, err := f.Client.KubeClient.ListNodes()
				gomega.Expect(err).To(gomega.BeNil())
				if len(nodes) > 1 {
					err = f.DeleteRouteEntry(&nodes[0])
					gomega.Expect(err).To(gomega.BeNil())

					err = f.AddRouteEntry(nodes[1].Spec.ProviderID, nodes[0].Spec.PodCIDR)
					gomega.Expect(err).To(gomega.BeNil())
				}

				err = f.ExpectRouteEqual()
				gomega.Expect(err).To(gomega.BeNil())
			})
		})

		ginkgo.Context("multi vpc tables", func() {
			ginkgo.It("multi vpc tables", func() {
				// create route table
				resp, err := f.Client.CloudClient.CreateRouteTable(context.TODO(), options.TestConfig.VPCID,
					"usedForCCME2etest")
				gomega.Expect(err).To(gomega.BeNil())
				defer func() {
					routes, err := f.Client.CloudClient.ListRoute(context.TODO(), resp.RouteTableId)
					gomega.Expect(err).To(gomega.BeNil())
					for _, t := range routes {
						err = wait.PollImmediate(5*time.Second, 2*time.Minute, func() (done bool, err error) {
							retErr := f.Client.CloudClient.DeleteRoute(context.TODO(), resp.RouteTableId,
								t.ProviderId, t.DestinationCIDR)
							return retErr == nil, nil
						})
						gomega.Expect(err).To(gomega.BeNil())
					}
					err = wait.PollImmediate(5*time.Second, 2*time.Minute, func() (bool, error) {
						_, err := f.Client.CloudClient.DeleteRouteTable(context.TODO(), resp.RouteTableId)
						if err != nil && strings.Contains(err.Error(), "IncorrectRouteTableStatus") {
							return false, nil
						}
						return err == nil, err
					})
					gomega.Expect(err).To(gomega.BeNil())
				}()

				routeTables, err := f.Client.CloudClient.DescribeRouteTableList(context.TODO(), options.TestConfig.VPCID)
				gomega.Expect(err).To(gomega.BeNil())
				gomega.Expect(routeTables).To(gomega.ContainElement(resp.RouteTableId))
				gomega.Expect(len(routeTables) > 1).To(gomega.BeTrue())
				// update ccm config
				if options.TestConfig.ClusterType == "ManagedKubernetes" {
					err = f.Client.ACKClient.ModifyClusterConfiguration(options.TestConfig.ClusterId,
						"cloud-controller-manager",
						map[string]string{"routeTableIDs": strings.Join(routeTables, ",")},
					)
					gomega.Expect(err).To(gomega.BeNil())
					defer func() {
						err = f.Client.ACKClient.ModifyClusterConfiguration(options.TestConfig.ClusterId,
							"cloud-controller-manager",
							map[string]string{"routeTableIDs": ""},
						)
						gomega.Expect(err).To(gomega.BeNil())
					}()

					raw := ctrlCfg.CloudCFG.Global.RouteTableIDS
					ctrlCfg.CloudCFG.Global.RouteTableIDS = strings.Join(routeTables, ",")
					defer func() {
						ctrlCfg.CloudCFG.Global.RouteTableIDS = raw
					}()
				}

				err = f.ExpectRouteEqual()
				gomega.Expect(err).To(gomega.BeNil())
			})
		})

		ginkgo.Context("sync NetworkAvailable status", func() {
			ginkgo.It("sync NetworkAvailable status", func(ctx ginkgo.SpecContext) {
				node, err := f.Client.KubeClient.GetLatestNode()
				gomega.Expect(err).To(gomega.BeNil())
				gomega.Expect(node).NotTo(gomega.BeNil())

				nodes := f.Client.KubeClient.CoreV1().Nodes()
				original := helper.GetNodeCondition(node, v1.NodeNetworkUnavailable)
				gomega.Expect(original).NotTo(gomega.BeNil())
				gomega.Expect(original.Status).To(gomega.Equal(v1.ConditionFalse))

				newNode := node.DeepCopy()
				injected := helper.GetNodeCondition(newNode, v1.NodeNetworkUnavailable)
				injected.Status = v1.ConditionTrue
				injected.Reason = "NoRouteCreated"
				injected.Message = "route controller e2e test: no route created"
				ginkgo.DeferCleanup(func(ctx context.Context) error {
					return retry.RetryOnConflict(retry.DefaultRetry, func() error {
						current, err := nodes.Get(ctx, node.Name, metav1.GetOptions{})
						if err != nil {
							return err
						}
						cond := helper.GetNodeCondition(current, v1.NodeNetworkUnavailable)
						// Only undo our own injection, never a newer controller update.
						if current.UID != node.UID || cond == nil || *cond != *injected {
							return nil
						}
						*cond = *original
						_, err = nodes.UpdateStatus(ctx, current, metav1.UpdateOptions{})
						return err
					})
				})
				patched, err := f.Client.KubeClient.PatchNodeStatus(node, newNode)
				gomega.Expect(err).To(gomega.BeNil())
				gomega.Expect(helper.GetNodeCondition(patched, v1.NodeNetworkUnavailable)).To(gomega.HaveField("Status", v1.ConditionTrue))

				// A status-only change waits for the periodic route sync (5m by default).
				gomega.Eventually(ctx, func(g gomega.Gomega) {
					current, err := nodes.Get(ctx, node.Name, metav1.GetOptions{})
					g.Expect(err).NotTo(gomega.HaveOccurred())
					g.Expect(current.UID).To(gomega.Equal(node.UID))
					cond := helper.GetNodeCondition(current, v1.NodeNetworkUnavailable)
					g.Expect(cond).NotTo(gomega.BeNil())
					g.Expect(cond.Status).To(gomega.Equal(v1.ConditionFalse))
				}, 6*time.Minute, 5*time.Second).Should(gomega.Succeed())
			})
		})

	})
}
