// Package ecsclient wraps the subset of the AWS ECS API that ecs-gangway
// needs to enumerate clusters, services, tasks and containers.
package ecsclient

import (
	"context"
	"fmt"
	"strings"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/config"
	"github.com/aws/aws-sdk-go-v2/service/ecs"
	"github.com/aws/aws-sdk-go-v2/service/ecs/types"
)

type Client struct {
	ecs *ecs.Client
}

// New builds a Client for the given region and (optional) named profile.
func New(ctx context.Context, region, profile string) (*Client, error) {
	var opts []func(*config.LoadOptions) error
	opts = append(opts, config.WithRegion(region))
	if profile != "" {
		opts = append(opts, config.WithSharedConfigProfile(profile))
	}

	cfg, err := config.LoadDefaultConfig(ctx, opts...)
	if err != nil {
		return nil, fmt.Errorf("loading AWS config: %w", err)
	}

	return &Client{ecs: ecs.NewFromConfig(cfg)}, nil
}

// lastPathSegment mirrors the bash script's `awk -F/ '{print $NF}'`, turning
// an ARN into its trailing name component.
func lastPathSegment(arn string) string {
	idx := strings.LastIndex(arn, "/")
	if idx == -1 {
		return arn
	}
	return arn[idx+1:]
}

// ListClusterNames returns the short names of all ECS clusters in the region.
func (c *Client) ListClusterNames(ctx context.Context) ([]string, error) {
	var names []string
	paginator := ecs.NewListClustersPaginator(c.ecs, &ecs.ListClustersInput{})
	for paginator.HasMorePages() {
		page, err := paginator.NextPage(ctx)
		if err != nil {
			return nil, fmt.Errorf("listing clusters: %w", err)
		}
		for _, arn := range page.ClusterArns {
			names = append(names, lastPathSegment(arn))
		}
	}
	return names, nil
}

// ListServiceNames returns the short names of all services in a cluster.
func (c *Client) ListServiceNames(ctx context.Context, cluster string) ([]string, error) {
	var names []string
	paginator := ecs.NewListServicesPaginator(c.ecs, &ecs.ListServicesInput{
		Cluster: aws.String(cluster),
	})
	for paginator.HasMorePages() {
		page, err := paginator.NextPage(ctx)
		if err != nil {
			return nil, fmt.Errorf("listing services: %w", err)
		}
		for _, arn := range page.ServiceArns {
			names = append(names, lastPathSegment(arn))
		}
	}
	return names, nil
}

// ListRunningTaskARNs returns the ARNs of RUNNING tasks for a service.
func (c *Client) ListRunningTaskARNs(ctx context.Context, cluster, service string) ([]string, error) {
	var arns []string
	paginator := ecs.NewListTasksPaginator(c.ecs, &ecs.ListTasksInput{
		Cluster:       aws.String(cluster),
		ServiceName:   aws.String(service),
		DesiredStatus: types.DesiredStatusRunning,
	})
	for paginator.HasMorePages() {
		page, err := paginator.NextPage(ctx)
		if err != nil {
			return nil, fmt.Errorf("listing tasks: %w", err)
		}
		arns = append(arns, page.TaskArns...)
	}
	return arns, nil
}

// ContainerNames returns the container names defined on a single task.
func (c *Client) ContainerNames(ctx context.Context, cluster, taskARN string) ([]string, error) {
	out, err := c.ecs.DescribeTasks(ctx, &ecs.DescribeTasksInput{
		Cluster: aws.String(cluster),
		Tasks:   []string{taskARN},
	})
	if err != nil {
		return nil, fmt.Errorf("describing task: %w", err)
	}
	if len(out.Tasks) == 0 {
		return nil, nil
	}

	var names []string
	for _, container := range out.Tasks[0].Containers {
		if container.Name != nil {
			names = append(names, *container.Name)
		}
	}
	return names, nil
}
