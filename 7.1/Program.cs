using System.Text.RegularExpressions;

public record Vector {
    public int X { get; set; }
    public int Y { get; set; }

    public Vector Add(Vector v){
        return new Vector{
            X = X + v.X,
            Y = Y + v.Y
        };
    }

    public Vector Midpoint(Vector v){
        return new Vector{
            X = (X + v.X) / 2,
            Y = (Y + v.Y) / 2
        };
    }

    public override string ToString(){
        return $"({X},{Y})";
    }
}

public enum PositionType {
    absolute,
    relative,
    midpoint,
}

public class Node {
    public required string Id { get ; set; }
    public PositionType Type { get; set; }
    public Vector? Position { get; set; }
    public string? Relative { get; set; }
    public string[]? MidpointOf { get; set; }
}

public partial class Program { 
    public static Vector GetPosition(Node node, Dictionary<string, Node> nodes){
        return node.Type switch
        {
            PositionType.relative => GetPosition(nodes[node.Relative!], nodes).Add(node.Position!),
            PositionType.midpoint => GetPosition(nodes[node.MidpointOf![0]], nodes)
                                        .Midpoint(GetPosition(nodes[node.MidpointOf![1]], nodes)),
            _ => node.Position!,
        };
    }

    public static async Task Main(){
        Dictionary<PositionType, Regex> regexes = new(){
            [PositionType.absolute] = new Regex("^(?<id>\\w+) is at (?<x>[-+\\d]+),(?<y>[-+\\d]+)$"),
            [PositionType.relative] = new Regex("^(?<id>\\w+) is (?<x>[-+\\d]+),(?<y>[-+\\d]+) from (?<rel>\\w+)$"),
            [PositionType.midpoint] = new Regex("^(?<id>\\w+) is between (?<ref1>\\w+) and (?<ref2>\\w+)$"),
        };

        Dictionary<string, Node> nodes = [];

        await foreach (var line in File.ReadLinesAsync("input.txt")){
            foreach(var (type, reg) in regexes){
                var m = reg.Match(line);
                if(!m.Success) continue;

                var id = m.Groups["id"]?.Value ?? throw new Exception("No id matched by regex");
                var x = m.Groups["x"]?.Value;
                var y = m.Groups["y"]?.Value;
                var rel = m.Groups["rel"]?.Value;
                var ref1 = m.Groups["ref1"]?.Value;
                var ref2 = m.Groups["ref2"]?.Value;
                
                // Console.WriteLine($"Location '{line}': {type}, {id}, {x}, {y}, {rel}, {ref1}, {ref2}");

                nodes[id] = new(){
                    Id = id,
                    Type = type,
                    Position = !string.IsNullOrEmpty(x) && !string.IsNullOrEmpty(y) ? new Vector{X = int.Parse(x), Y = int.Parse(y)} : null,
                    Relative = rel,
                    MidpointOf = !string.IsNullOrEmpty(ref1) && !string.IsNullOrEmpty(ref2) ? [ref1, ref2] : null,
                };
            }
        }

        var shovel = nodes["SHOVEL"] ?? throw new Exception("No shovel");

        Console.WriteLine(GetPosition(shovel, nodes));
    }
}
