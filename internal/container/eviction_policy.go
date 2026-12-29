package container

import (
	"context"
	"log"
	"math/rand/v2"

	"github.com/docker/docker/api/types/container"
	"github.com/docker/docker/api/types/filters"
	"github.com/docker/docker/api/types/image"
	"github.com/docker/docker/client"
)

type EvictionPolicy interface {
	Evict(imgName string, cli *client.Client, ctx context.Context) error
}

var policy EvictionPolicy

// TODO If a new eviction policy is added, manage the relative parameters

// ConfEvictionPolicy configure the eviction policy with the specified parameters
func ConfEvictionPolicy(conf string, params ...any) {
	switch conf {
	default:
		policy = &RandomEvictionPolicy{
			probability: params[0].(float64),
		}
	}
}

func GetEvictionPolicy() EvictionPolicy {
	if policy == nil {
		return &RandomEvictionPolicy{}
	}

	return policy
}

type RandomEvictionPolicy struct {
	probability float64
}

// Evict delete the specified image applying the random eviction policy
func (rp *RandomEvictionPolicy) Evict(imgName string, cli *client.Client, ctx context.Context) error {
	if rand.Float64() < rp.probability {
		return deleteIfUnused(imgName, cli, ctx)
	}

	log.Printf("Eviction policy not applied for image %s", imgName)
	return nil
}

// deleteIfUnused search all the container that reference the specified image and delete the image only if is not used
// This function is the core of each eviction policy
func deleteIfUnused(imageId string, cli *client.Client, ctx context.Context) error {
	args := filters.NewArgs()
	args.Add("ancestor", imageId)

	// Get the containers list which use the specified image
	containers, err := cli.ContainerList(ctx, container.ListOptions{
		All:     true, // include stopped and paused containers
		Filters: args,
	})

	if err != nil {
		return err
	}

	// If containers list len is 0, the image is not used so it can be deleted
	if len(containers) == 0 {
		_, err := cli.ImageRemove(ctx, imageId, image.RemoveOptions{
			Force:         true,
			PruneChildren: true,
		})

		if err != nil {
			return err
		}

		log.Printf("Removed %s image", imageId)
	}

	return nil
}
